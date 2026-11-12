package tests

/*
func TestSocketConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		address string
	}{
		{"invalid format", "invalid"},
		{"hostname", "localhost:1234"},
		{"all interfaces", "0.0.0.0:1234"},
		{"private IP", "192.168.1.10:1234"},
		{"empty host", ":1234"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			modellib.Validate(context.Background(), &SocketConfig{)

				receiver, err := NewReceiver(
				&ReceiverConfig{
				MaxMessageSize: 1024,
				ReadTimeout:    time.Second,
			},
				tt.address,
			)

				if receiver != nil {
				t.Error("expected nil receiver")
			}

				if !errors.Is(err, ErrInvalidListenAddress) {
				t.Fatalf(
				"error = %v, want %v",
				err,
				ErrInvalidListenAddress,
			)
			}
			})
		}
	}

	func TestNewReceiverIPv6Loopback(t *testing.T) {
		receiver, err := NewReceiver(
			&ReceiverConfig{
				MaxMessageSize: 1024,
				ReadTimeout:    time.Second,
			},
			"[::1]:0",
		)

		if err != nil {
			t.Fatalf("NewReceiver() error = %v", err)
		}

		if receiver == nil {
			t.Fatal("expected non-nil receiver")
		}
	}
 */
