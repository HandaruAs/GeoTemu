package main

import "testing"

func TestValidateTargetOnlyAllowsLocalDevelopmentDatabase(t *testing.T) {
	tests := []struct {
		name        string
		appEnv      string
		databaseURL string
		wantErr     bool
	}{
		{name: "local development", appEnv: "development", databaseURL: "postgres://user:pass@localhost:5432/geotemu"},
		{name: "loopback ip", appEnv: "development", databaseURL: "postgres://user:pass@127.0.0.1:5432/geotemu"},
		{name: "production", appEnv: "production", databaseURL: "postgres://user:pass@localhost:5432/geotemu", wantErr: true},
		{name: "remote database", appEnv: "development", databaseURL: "postgres://user:pass@db.example.com:5432/geotemu", wantErr: true},
		{name: "invalid url", appEnv: "development", databaseURL: "not-a-url", wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validateTarget(test.appEnv, test.databaseURL)
			if (err != nil) != test.wantErr {
				t.Fatalf("validateTarget() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}

func TestLoadMigrationsAreContiguous(t *testing.T) {
	got, err := loadMigrations()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 13 {
		t.Fatalf("loaded %d migrations, want 13", len(got))
	}
	for i, migration := range got {
		if migration.version != i+1 {
			t.Fatalf("migration at index %d has version %d", i, migration.version)
		}
	}
}
