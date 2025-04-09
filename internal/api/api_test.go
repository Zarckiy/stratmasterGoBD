package api

import (
	"reflect"
	"testing"
)

// func Test_generateURL(t *testing.T) {
// 	type args struct {
// 		url       string
// 		flag      string
// 		flagHttps bool
// 	}
// 	tests := []struct {
// 		name    string
// 		args    args
// 		want    string
// 		wantErr bool
// 	}{
//
// 	}
// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			got, err := generateURL(tt.args.url, tt.args.flag, tt.args.flagHttps)
// 			if (err != nil) != tt.wantErr {
// 				t.Errorf("generateURL() error = %v, wantErr %v", err, tt.wantErr)
// 				return
// 			}
// 			if got != tt.want {
// 				t.Errorf("generateURL() = %v, want %v", got, tt.want)
// 			}
// 		})
// 	}
// }

func TestAPIClient_Auth(t *testing.T) {
	tests := []struct {
		name    string
		c       *APIClient
		want    *AuthResponse
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.c.Auth()
			if (err != nil) != tt.wantErr {
				t.Errorf("APIClient.Auth() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("APIClient.Auth() = %v, want %v", got, tt.want)
			}
		})
	}
}
