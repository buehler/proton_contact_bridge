package main

/*
#include <stdint.h>

typedef void (*SyncActivityCallback)(uint8_t active);

static inline void callSyncActivityCallback(SyncActivityCallback callback, uint8_t active) {
    callback(active);
}
*/
import "C"

import "proton_go_api_bridge/native/syncactivity"

//export RegisterSyncActivityCallback
func RegisterSyncActivityCallback(id C.uint32_t, callback C.SyncActivityCallback) {
	if callback == nil {
		return
	}
	syncactivity.Register(uint32(id), func(active bool) {
		var value C.uint8_t
		if active {
			value = 1
		}
		C.callSyncActivityCallback(callback, value)
	})
}

//export UnregisterSyncActivityCallback
func UnregisterSyncActivityCallback(id C.uint32_t) {
	syncactivity.Unregister(uint32(id))
}
