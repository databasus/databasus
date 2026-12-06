package sessions

import "strings"

// It is fixed at sign-in from the User-Agent, which is not kept.
type Device string

const (
	DeviceIPhone  Device = "IPHONE"
	DeviceIPad    Device = "IPAD"
	DeviceAndroid Device = "ANDROID"
	DeviceWindows Device = "WINDOWS"
	DeviceMacOS   Device = "MACOS"
	DeviceLinux   Device = "LINUX"
	DeviceOther   Device = "OTHER"
)

// ClassifyDevice checks Android before Linux, because Android browsers also name Linux. iPadOS in its
// default desktop mode describes itself as a Mac and is classified as one.
func ClassifyDevice(userAgent string) Device {
	for _, marker := range []struct {
		text   string
		device Device
	}{
		{text: "iPhone", device: DeviceIPhone},
		{text: "iPad", device: DeviceIPad},
		{text: "Android", device: DeviceAndroid},
		{text: "Windows", device: DeviceWindows},
		{text: "Mac OS X", device: DeviceMacOS},
		{text: "Linux", device: DeviceLinux},
	} {
		if strings.Contains(userAgent, marker.text) {
			return marker.device
		}
	}

	return DeviceOther
}
