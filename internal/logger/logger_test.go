package logger

import (
	"log/slog"
	"os"
	"reflect"
	"testing"
)

func TestInit(t *testing.T) {
	tests := []struct {
		level   string
		format  string
		output  string
		wantErr bool
	}{
		{"debug", "json", "stdout", false},
		{"info", "text", "stdout", false},
		{"warn", "json", "logfile.log", false},
		{"error", "text", "logfile.log", false},
		{"invalid", "json", "stdout", true},
		{"debug", "invalid", "stdout", true},
	}

	for _, tt := range tests {
		t.Run(tt.level+"_"+tt.format+"_"+tt.output, func(t *testing.T) {
			err := Init(tt.level, tt.format, tt.output)
			if (err != nil) != tt.wantErr {
				t.Errorf("Init() error = %v, wantErr %v", err, tt.wantErr)
			}

			// Clean up if a file was created
			if tt.output != "stdout" && !tt.wantErr {
				os.Remove(tt.output)
			}
		})
	}
}

func TestGetLogger(t *testing.T) {
	tests := []struct {
		name string
		want *slog.Logger
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetLogger(); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetLogger() = %v, want %v", got, tt.want)
			}
		})
	}
}
