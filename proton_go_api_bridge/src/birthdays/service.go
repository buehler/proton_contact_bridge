package birthdays

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/ProtonMail/go-proton-api"
	"github.com/ProtonMail/gopenpgp/v2/crypto"
	"gorm.io/gorm"

	"proton_go_api_bridge/native/auth"
	"proton_go_api_bridge/native/database"
	"proton_go_api_bridge/native/database/models"
	"proton_go_api_bridge/native/syncactivity"
)

var Instance = &Service{}

type Service struct {
	transition sync.Mutex
	mu         sync.Mutex
	suspended  bool
	pending    bool
	done       chan struct{}
	cancel     context.CancelFunc
	processed  int
	total      int

	accountMu sync.Mutex
	client    *proton.Client
	accountID string
}

type Status struct {
	models.BirthdaySync
	PendingCleanup int64
	Running        bool
	Processed      int
	Total          int
}

func (s *Service) account(ctx context.Context, client *proton.Client) (string, error) {
	s.accountMu.Lock()
	defer s.accountMu.Unlock()
	if s.client == client && s.accountID != "" {
		return s.accountID, nil
	}
	user, err := client.GetUser(ctx)
	if err != nil {
		return "", err
	}
	if user.ID == "" {
		return "", errors.New("Proton returned no account ID")
	}

	s.client, s.accountID = client, user.ID
	return user.ID, nil
}

func birthdayDB() (*gorm.DB, error) {
	if database.DatabaseError != nil {
		return nil, database.DatabaseError
	}
	if database.Instance == nil {
		return nil, errors.New("birthday sync database is unavailable")
	}
	return database.Instance, nil
}

func loadSettings(db *gorm.DB, accountID string) (models.BirthdaySync, error) {
	settings := models.BirthdaySync{AccountID: accountID}
	err := db.First(&settings, "account_id = ?", accountID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		err = nil
	}
	return settings, err
}

func (s *Service) Status(ctx context.Context) (Status, error) {
	var status Status
	db, err := birthdayDB()
	if err != nil {
		return status, err
	}
	db = db.WithContext(ctx)
	var configs int64
	if err := db.Model(&models.BirthdaySync{}).Count(&configs).Error; err != nil || configs == 0 {
		return status, err
	}
	err = auth.Instance.WithClient(func(client *proton.Client) error {
		accountID, err := s.account(ctx, client)
		if err != nil {
			return err
		}
		status.BirthdaySync, err = loadSettings(db, accountID)
		if err != nil {
			return err
		}
		pending := db.Model(&models.BirthdaySeries{}).Where("account_id = ?", accountID)
		if !status.Resetting {
			pending = pending.Where("calendar_id <> ?", status.CalendarID)
		}
		return pending.Count(&status.PendingCleanup).Error
	})
	s.mu.Lock()
	status.Running = s.done != nil && (status.Enabled || status.Resetting)
	status.Processed, status.Total = s.processed, s.total
	s.mu.Unlock()
	return status, err
}

func (s *Service) Configure(ctx context.Context, enabled bool, calendarID string) error {
	return s.Quiesce(func() error {
		db, err := birthdayDB()
		if err != nil {
			return err
		}
		db = db.WithContext(ctx)
		return auth.Instance.WithAuthenticatedResources(func(client *proton.Client, _ *crypto.KeyRing, addresses map[string]*crypto.KeyRing) error {
			accountID, err := s.account(ctx, client)
			if err != nil {
				return err
			}
			settings, err := loadSettings(db, accountID)
			if err != nil {
				return err
			}
			if settings.Resetting {
				return errors.New("finish resetting birthday sync first")
			}
			if enabled {
				if calendarID == "" {
					return errors.New("select an existing Proton calendar")
				}
				calendar, err := client.GetCalendar(ctx, calendarID)
				if err != nil {
					return err
				}
				if !canSelect(calendar) {
					return errors.New("this Proton calendar is read-only or unavailable")
				}
				keys, err := getCalendarAccess(ctx, client, addresses, calendarID, true)
				if err != nil {
					return err
				}
				keys.clear()
				if settings.CalendarID != calendarID {
					settings.Cursor = ""
				}
				settings.CalendarID = calendarID
				settings.CalendarName = calendarLabel(calendar, keys.memberName)
			}

			settings.Enabled = enabled
			settings.LastError = ""
			return db.Save(&settings).Error
		})
	})
}

func (s *Service) Reset(ctx context.Context) error {
	err := s.Quiesce(func() error {
		db, err := birthdayDB()
		if err != nil {
			return err
		}
		db = db.WithContext(ctx)
		return auth.Instance.WithClient(func(client *proton.Client) error {
			accountID, err := s.account(ctx, client)
			if err != nil {
				return err
			}
			settings, err := loadSettings(db, accountID)
			if err != nil || settings.CalendarID == "" {
				return err
			}
			settings.Enabled = false
			settings.Resetting = true
			settings.LastError = ""
			return db.Save(&settings).Error
		})
	})
	if err == nil {
		s.Queue()
	}
	return err
}

// Quiesce serializes config changes and storage teardown with calendar writes.
func (s *Service) Quiesce(action func() error) error {
	s.transition.Lock()
	defer s.transition.Unlock()
	s.mu.Lock()
	s.suspended, s.pending = true, false
	done := s.done
	if s.cancel != nil {
		s.cancel()
	}
	s.mu.Unlock()
	if done != nil {
		<-done
	}
	defer func() {
		s.mu.Lock()
		s.suspended = false
		s.mu.Unlock()
	}()
	return action()
}

func (s *Service) Queue() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.suspended {
		return
	}
	if s.done != nil {
		s.pending = true
		return
	}
	s.done = make(chan struct{})
	syncactivity.Begin()
	go s.runQueue()
}

func (s *Service) runQueue() {
	for {
		s.mu.Lock()
		if s.suspended {
			s.finishLocked()
			s.mu.Unlock()
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		s.cancel = cancel
		s.processed, s.total = 0, 0
		s.mu.Unlock()

		s.run(ctx)
		cancel()

		s.mu.Lock()
		s.cancel = nil
		if !s.pending || s.suspended {
			s.finishLocked()
			s.mu.Unlock()
			return
		}
		s.pending = false
		s.mu.Unlock()
	}
}

func (s *Service) finishLocked() {
	syncactivity.End()
	close(s.done)
	s.done = nil
	s.pending = false
}

func (s *Service) progress(processed, total int) {
	s.mu.Lock()
	s.processed, s.total = processed, total
	s.mu.Unlock()
}

func (s *Service) run(ctx context.Context) {
	db, err := birthdayDB()
	if err != nil {
		slog.Warn("Birthday sync database unavailable")
		return
	}
	var configs int64
	if err := db.WithContext(ctx).Model(&models.BirthdaySync{}).
		Where("enabled = ? OR resetting = ?", true, true).Count(&configs).Error; err != nil || configs == 0 {
		return
	}

	var settings models.BirthdaySync
	err = auth.Instance.WithAuthenticatedResources(func(client *proton.Client, _ *crypto.KeyRing, addresses map[string]*crypto.KeyRing) error {
		accountID, err := s.account(ctx, client)
		if err != nil {
			return err
		}
		settings, err = loadSettings(db.WithContext(ctx), accountID)
		if err != nil || settings.CalendarID == "" {
			return err
		}
		run := reconciliation{
			ctx: ctx, db: db.WithContext(ctx), settings: &settings,
			client: client, addresses: addresses, progress: s.progress,
		}
		if settings.Resetting {
			return run.reset()
		}
		if settings.Enabled {
			return run.sync()
		}
		return nil
	})
	if errors.Is(err, context.Canceled) || errors.Is(ctx.Err(), context.Canceled) {
		return
	}
	if err != nil {
		slog.Warn("Birthday calendar sync failed", slog.Any("error", err))
	}
	if settings.CalendarID != "" && (settings.Enabled || settings.Resetting) {
		message := statusMessage(err)
		if result := db.Model(&settings).Update("last_error", message); result.Error != nil {
			slog.Warn("Could not save birthday sync status", slog.Any("error", result.Error))
		}
	}
}

func statusMessage(err error) string {
	var apiError *proton.APIError
	switch {
	case err == nil:
		return ""
	case errors.Is(err, errCalendarAccess):
		return "The selected calendar is unavailable or its keys are locked."
	case errors.Is(err, errCreateSettling):
		return "Proton may still be processing an interrupted write. Retry shortly."
	case errors.Is(err, errDuplicateSeries):
		return "Proton returned more than one series for the same birthday event."
	case errors.Is(err, context.DeadlineExceeded):
		return "Calendar sync timed out. Progress was saved."
	case errors.As(err, &apiError) && apiError.Status == 429:
		return "Proton rate limited calendar sync. Progress was saved."
	default:
		return "Proton Calendar could not be synced. Progress was saved."
	}
}
