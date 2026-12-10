package models

// BirthdaySync stores the target and cursor for the active Proton account.
type BirthdaySync struct {
	AccountID    string `gorm:"primaryKey"`
	CalendarID   string
	CalendarName string
	Enabled      bool
	Resetting    bool
	Cursor       string
	LastError    string
}

// BirthdaySeries survives the deletion of its source contact and records a
// create before the remote ID is known.
type BirthdaySeries struct {
	UID               string `gorm:"primaryKey"`
	AccountID         string `gorm:"index"`
	CalendarID        string `gorm:"index"`
	ContactID         string
	Kind              string
	EventID           string
	Title             string
	StartDate         string
	NeedsLookup       bool
	CreateAttemptedAt int64
}

func (BirthdaySeries) TableName() string { return "birthday_series" }
