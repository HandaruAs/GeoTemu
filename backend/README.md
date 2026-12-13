# Backend database

From this directory, apply pending migrations to the local development database with:

```sh
go run ./cmd/migrate
```

The command only accepts `APP_ENV=development` and a database hosted on localhost. It preserves existing data, records a baseline when it recognizes a complete legacy schema, and applies only pending migrations. It refuses to modify a partial or inconsistent schema.

Demo accounts are separate from schema migrations. To create or refresh them in development, use `go run ./cmd/seed-demo` with the demo password environment variables set for that process. The demo post marker is placed at SMPN 02 Pronojiwo and remains closed because its current operating status has not been verified.
