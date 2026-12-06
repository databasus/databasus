package sessions

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestClassifyDevice(t *testing.T) {
	t.Parallel()

	for _, scenario := range []struct {
		name      string
		userAgent string
		device    Device
	}{
		{
			name:      "returns IPHONE for safari on an iphone",
			userAgent: "Mozilla/5.0 (iPhone; CPU iPhone OS 18_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.1 Mobile/15E148 Safari/604.1",
			device:    DeviceIPhone,
		},
		{
			name:      "returns IPAD for safari on an ipad in mobile mode",
			userAgent: "Mozilla/5.0 (iPad; CPU OS 18_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.1 Mobile/15E148 Safari/604.1",
			device:    DeviceIPad,
		},
		{
			name:      "returns ANDROID for chrome on android before matching linux",
			userAgent: "Mozilla/5.0 (Linux; Android 15; Pixel 9) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36",
			device:    DeviceAndroid,
		},
		{
			name:      "returns WINDOWS for edge on windows",
			userAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36 Edg/131.0.0.0",
			device:    DeviceWindows,
		},
		{
			name:      "returns MACOS for safari on a mac",
			userAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.1 Safari/605.1.15",
			device:    DeviceMacOS,
		},
		{
			name:      "returns LINUX for firefox on linux",
			userAgent: "Mozilla/5.0 (X11; Linux x86_64; rv:133.0) Gecko/20100101 Firefox/133.0",
			device:    DeviceLinux,
		},
		{name: "returns OTHER without a user agent", userAgent: "", device: DeviceOther},
		{name: "returns OTHER with an unknown client", userAgent: "curl/8.11.0", device: DeviceOther},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, scenario.device, ClassifyDevice(scenario.userAgent))
		})
	}
}
