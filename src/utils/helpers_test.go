package utils

import (
	"reflect"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"github.com/ZaphCode/clean-arch/src/domain"
)

func TestItemInSlice(t *testing.T) {
	type args[T any] struct {
		a    T
		list []T
	}
	tests := []struct {
		name string
		args args[string]
		want bool
	}{
		{
			name: "in array",
			args: args[string]{
				a:    "test",
				list: []string{"t", "te", "test"},
			},
			want: true,
		},
		{
			name: "not in array",
			args: args[string]{
				a:    "uwu",
				list: []string{"t", "te", "test"},
			},
			want: false,
		},
		{
			name: "ivalid provider",
			args: args[string]{
				a:    "uwu",
				list: []string{"google", "discord", "github"},
			},
			want: false,
		},
		{
			name: "valid role",
			args: args[string]{
				a:    domain.UserRole,
				list: domain.GetUserRoles(),
			},
			want: true,
		},
	}
	for i, tt := range tests {
		tt = tests[i]
		t.Run(tt.name, func(t *testing.T) {
			if got := ItemInSlice(tt.args.a, tt.args.list); got != tt.want {
				t.Errorf("ItemInSlice() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRandomString(t *testing.T) {
	testCases := []struct {
		desc string
		l    int
	}{
		{
			desc: "20 characters length",
			l:    20,
		},
		{
			desc: "10 characters length",
			l:    10,
		},
		{
			desc: "15 characters length",
			l:    15,
		},
	}
	for i, tC := range testCases {
		tC = testCases[i]
		t.Run(tC.desc, func(t *testing.T) {
			rs := RandomString(tC.l)

			require.Equal(t, tC.l, len(rs), "invalid length")

			t.Log(rs)
		})
	}
}

func TestGenerateUUID(t *testing.T) {
	ids := "\n\n"

	for i := 0; i < 5; i++ {
		assert.NotPanics(t, func() {
			id := uuid.New()
			ids += " - " + id.String() + "\n"
		}, "some uuid fail")
	}

	t.Log(ids)
}

func TestGenerateHashPassword(t *testing.T) {
	password := "password1234"

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	assert.NoError(t, err, "should be nil")

	t.Logf("\n\n - %s\n\n", string(hash))
}

func TestGetStructFields(t *testing.T) {
	type veicle struct {
		speed int
		Name  string
	}

	type moto struct {
		veicle
		Wheels int
		brand  string
	}

	type args struct {
		s interface{}
	}

	tests := []struct {
		name    string
		args    args
		want    []string
		wantErr bool
	}{
		{
			name:    "Get the composited field",
			args:    args{s: new(moto)},
			want:    []string{"veicle", "Wheels", "brand"},
			wantErr: false,
		},
		{
			name:    "Empty struct",
			args:    args{s: struct{}{}},
			want:    []string{},
			wantErr: false,
		},
		{
			name:    "Empty struct pointer",
			args:    args{s: &struct{}{}},
			want:    []string{},
			wantErr: false,
		},
		{
			name: "Normal work",
			args: args{s: struct {
				Name   string
				Age    int
				Single bool
			}{"Carlos", 24, true}},
			want:    []string{"Name", "Age", "Single"},
			wantErr: false,
		},
		{
			name: "Normal work with pointer",
			args: args{s: &struct {
				Amount float32
				Tags   []string
			}{}},
			want:    []string{"Amount", "Tags"},
			wantErr: false,
		},
		{
			name: "Normal work with new() struct",
			args: args{s: new(struct {
				Amount int
				Name   string
			})},
			want:    []string{"Amount", "Name"},
			wantErr: false,
		},
		{
			name:    "Normal work with new() struct",
			args:    args{s: new(int)},
			want:    nil,
			wantErr: true,
		},
		{
			name:    "Not struct",
			args:    args{s: "sexo"},
			want:    nil,
			wantErr: true,
		},
		{
			name:    "Nil value",
			args:    args{s: nil},
			want:    nil,
			wantErr: true,
		},
	}

	for i, tt := range tests {
		tt = tests[i]
		t.Run(tt.name, func(t *testing.T) {
			r := require.New(t)

			got, err := GetStructFields(tt.args.s)

			r.Equal(tt.wantErr, (err != nil), "expect err fail")

			r.Equalf(tt.want, got, "GetStructFields() = %v, want %v", got, tt.want)
		})
	}
}

func TestGetStructField(t *testing.T) {
	type args struct {
		strc      interface{}
		fieldName string
	}

	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			name: "Proper work",
			args: args{
				strc:      struct{ Name string }{"John Doe"},
				fieldName: "Name",
			},
			wantErr: false,
		},
		{
			name: "Not field",
			args: args{
				strc:      struct{ Name string }{"John Doe"},
				fieldName: "Email",
			},
			wantErr: true,
		},
		{
			name: "Not field in pointer",
			args: args{
				strc:      &struct{ Name string }{"John Doe"},
				fieldName: "Email",
			},
			wantErr: true,
		},
		{
			name: "existing zero field",
			args: args{
				strc:      struct{ Name string }{},
				fieldName: "Name",
			},
			wantErr: false,
		},
		{
			name: "Nil input",
			args: args{
				strc:      nil,
				fieldName: "Name",
			},
			wantErr: true,
		},
		{
			name: "Not struct",
			args: args{
				strc:      "Sexo",
				fieldName: "Name",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			got, err := GetStructField(tt.args.strc, tt.args.fieldName)

			if (err != nil) != tt.wantErr {
				t.Errorf("GetStructAttr() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if err == nil {
				t.Log(got)
				t.Logf("%T", got)
			}
		})
	}
}

func TestIsZeroValue(t *testing.T) {
	testCases := []struct {
		desc   string
		value  interface{}
		expect bool
	}{
		{
			desc:   "no zero string",
			value:  "hello",
			expect: false,
		},
		{
			desc:   "zero string",
			value:  "",
			expect: true,
		},
		{
			desc:   "no zero int",
			value:  10,
			expect: false,
		},
		{
			desc:   "zero int",
			value:  0,
			expect: true,
		},
		{
			desc:   "no zero float",
			value:  float32(154),
			expect: false,
		},
		{
			desc:   "no zero struct",
			value:  struct{ A int }{1},
			expect: false,
		},
		{
			desc:   "zero struct",
			value:  struct{ A string }{},
			expect: true,
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			require.Equal(t, tC.expect, IsZeroValue(tC.value), "wrong result")
		})
	}
}

func TestStructToMap(t *testing.T) {
	type args struct {
		strc interface{}
	}
	tests := []struct {
		name string
		args args
		want map[string]any
	}{
		{
			name: "normal fields",
			args: args{
				strc: struct {
					Name  string
					Age   int
					Check bool
				}{"A", 2, true},
			},
			want: map[string]any{
				"Name":  "A",
				"Age":   2,
				"Check": true,
			},
		},
		{
			name: "skip zero",
			args: args{
				strc: struct {
					Name  string
					Age   int
					Check bool
				}{"", 2, true},
			},
			want: map[string]any{
				"Age":   2,
				"Check": true,
			},
		},
		{
			name: "skip nil",
			args: args{
				strc: struct {
					Name  string
					Age   *int
					Check *bool
				}{"B", nil, nil},
			},
			want: map[string]any{
				"Name": "B",
			},
		},
		{
			name: "accept ptr values",
			args: args{
				strc: struct {
					Name  *string
					Age   *int
					Check *bool
				}{PTR("C"), PTR(24), nil},
			},
			want: map[string]any{
				"Name": "C",
				"Age":  24,
			},
		},
		{
			name: "accept ptr values",
			args: args{
				strc: struct {
					Name  string
					Age   *int
					Check *bool
				}{Check: PTR(false)},
			},
			want: map[string]any{
				"Check": false,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StructToMap(tt.args.strc); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("StructToUpdateMap() = %v, want %v", got, tt.want)
			}
		})
	}
}
