package wifi_test

import (
	"errors"
	"fmt"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	myWifi "github.com/Madmaxvas/task-6/internal/wifi"
)

var errExpected = errors.New("expected error")

type rowTestSysInfo struct {
	addrs       []string
	errExpected error
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	testTable := []rowTestSysInfo{
		{
			addrs:       []string{"00:11:22:33:44:55", "aa:bb:cc:dd:ee:ff"},
			errExpected: nil,
		},
		{
			addrs:       nil,
			errExpected: errExpected,
		},
	}

	for idx, row := range testTable {
		mockWifi := NewWiFi(t)
		wifiService := myWifi.New(mockWifi)

		mockWifi.On("Interfaces").Return(mockIfaces(row.addrs), row.errExpected)

		actualAddrs, err := wifiService.GetAddresses()

		if row.errExpected != nil {
			require.ErrorIs(t, err, row.errExpected, "row: %d", idx)
			require.Nil(t, actualAddrs, "row: %d", idx)

			continue
		}

		require.NoError(t, err, "row: %d", idx)
		require.Equal(t, parseMACs(row.addrs), actualAddrs, "row: %d", idx)
	}
}

func mockIfaces(addrs []string) []*wifi.Interface {
	interfaces := make([]*wifi.Interface, 0, len(addrs))

	for idx, addrStr := range addrs {
		hwAddr := parseMAC(addrStr)
		if hwAddr == nil {
			continue
		}

		iface := &wifi.Interface{
			Index:        idx + 1,
			Name:         fmt.Sprintf("eth%d", idx+1),
			HardwareAddr: hwAddr,
			PHY:          1,
			Device:       1,
			Type:         wifi.InterfaceTypeAPVLAN,
			Frequency:    0,
		}

		interfaces = append(interfaces, iface)
	}

	return interfaces
}

func parseMACs(macStrs []string) []net.HardwareAddr {
	addrs := make([]net.HardwareAddr, 0, len(macStrs))

	for _, addr := range macStrs {
		addrs = append(addrs, parseMAC(addr))
	}

	return addrs
}

func parseMAC(macStr string) net.HardwareAddr {
	hwAddr, err := net.ParseMAC(macStr)
	if err != nil {
		return nil
	}

	return hwAddr
}
