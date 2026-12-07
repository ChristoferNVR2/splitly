package env

import "testing"

const key = "SPLITLY_ENV_TEST"

func TestGetString(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  string
	}{
		{name: "set value wins", value: "custom", want: "custom"},
		{name: "empty value uses the fallback", value: "", want: "fallback"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(key, tt.value)

			if got := GetString(key, "fallback"); got != tt.want {
				t.Errorf("GetString() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGetRequired(t *testing.T) {
	t.Run("set value", func(t *testing.T) {
		t.Setenv(key, "custom")

		got, err := GetRequired(key)
		if err != nil || got != "custom" {
			t.Errorf("GetRequired() = %q, %v, want %q, nil", got, err, "custom")
		}
	})

	t.Run("empty value is an error naming the variable", func(t *testing.T) {
		t.Setenv(key, "")

		_, err := GetRequired(key)
		want := key + " is required"
		if err == nil || err.Error() != want {
			t.Errorf("GetRequired() error = %v, want %q", err, want)
		}
	})
}

func TestGetInt(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    int
		wantErr bool
	}{
		{name: "set value wins", value: "42", want: 42},
		{name: "empty value uses the fallback", value: "", want: 7},
		{name: "non-integer is an error", value: "many", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(key, tt.value)

			got, err := GetInt(key, 7)
			if (err != nil) != tt.wantErr {
				t.Fatalf("GetInt() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("GetInt() = %d, want %d", got, tt.want)
			}
		})
	}
}
