package common

import "testing"

func TestGenerateURL(t *testing.T) {
	type args struct {
		url            string
		flag           string
		flagHttps      bool
		optionalParams []string
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
	}{
		{
			name: "Нормальный тест для узлов с флагом true",
			args: args{
				url:       "minepass.vork.severstal.severstalgroup.com",
				flag:      "nodes",
				flagHttps: true,
			},
			want:    "https://map.minepass.vork.severstal.severstalgroup.com/api/v1/node-object/mapped",
			wantErr: false,
		},
		{
			name: "Нормальный тест для узлов с флагом false",
			args: args{
				url:       "minepass.vork.severstal.severstalgroup.com",
				flag:      "nodes",
				flagHttps: false,
			},
			want:    "http://map.minepass.vork.severstal.severstalgroup.com/api/v1/node-object/mapped",
			wantErr: false,
		},
		{
			name: "Нормальный тест для персонала с флагом true",
			args: args{
				url:       "minepass.vork.severstal.severstalgroup.com",
				flag:      "staff",
				flagHttps: true,
			},
			want:    "https://map.minepass.vork.severstal.severstalgroup.com/api/v1/sessions/staff",
			wantErr: false,
		},
		{
			name: "Нормальный тест для персонала с флагом false",
			args: args{
				url:       "minepass.vork.severstal.severstalgroup.com",
				flag:      "staff",
				flagHttps: false,
			},
			want:    "http://map.minepass.vork.severstal.severstalgroup.com/api/v1/sessions/staff",
			wantErr: false,
		},
		{
			name: "Нормальный тест для газов с флагом true",
			args: args{
				url:       "minepass.vork.severstal.severstalgroup.com",
				flag:      "gas",
				flagHttps: true,
			},
			want:    "https://map.minepass.vork.severstal.severstalgroup.com/api/v1/sensor/list?page=1&size=10000",
			wantErr: false,
		},
		{
			name: "Нормальный тест для газов с флагом false",
			args: args{
				url:       "minepass.vork.severstal.severstalgroup.com",
				flag:      "gas",
				flagHttps: false,
			},
			want:    "http://map.minepass.vork.severstal.severstalgroup.com/api/v1/sensor/list?page=1&size=10000",
			wantErr: false,
		},
		{
			name: "Не корректный тест для газов с флагом false",
			args: args{
				url:       "minepass.vork.severstal.severstalgroup.com",
				flag:      "gaвs",
				flagHttps: false,
			},
			want:    "",
			wantErr: true,
		},
		{
			name: "Нормальный тест для одного узла ",
			args: args{
				url:       "minepass.shdnk-1.erg.kz",
				flag:      "oneNodeHistory",
				flagHttps: true,
				optionalParams: []string{
					"303331",
					"1661972400000",
					"1739559540000",
					"430",
					"200",
				},
			},
			want:    "https://map.minepass.shdnk-1.erg.kz/api/v1/history/hb?sna=303331&timestampFrom=1661972400000&timestampTo=1739559540000&page=430&size=200",
			wantErr: false,
		},
		{
			name: "Нормальный тест для фонарей из админки ",
			args: args{
				url:            "minepass.rpm",
				flag:           "lampFromAdmin",
				flagHttps:      false,
				optionalParams: []string{},
			},
			want:    "http://adminapi.minepass.rpm/v1/api/net-object",
			wantErr: false,
		},
		{
			name: "Нормальный тест для фонарей по одному из мапа ",
			args: args{
				url:       "minepass.rpm",
				flag:      "lampHistoryFromMap",
				flagHttps: false,
				optionalParams: []string{
					"30262",
					"1743620400000",
					"1743706740000",
					"1",
					"200",
				},
			},
			want:    "http://map.minepass.rpm/api/v1/history/tag?sna=30262&ts_from=1743620400000&ts_to=1743706740000&size=200&page=1",
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GenerateURL(tt.args.url, tt.args.flag, tt.args.flagHttps, tt.args.optionalParams...)
			if (err != nil) != tt.wantErr {
				t.Errorf("GenerateURL() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("GenerateURL() = %v, want %v", got, tt.want)
			}
		})
	}
}
