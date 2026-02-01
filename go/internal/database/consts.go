package database

const (
	EnvDBUser = "DB_USER"
	EnvDBPass = "DB_PASS"
	EnvDBName = "DB_NAME"
	EnvDBHost = "DB_HOST"

	DefaultDBHost = "localhost"

	DSNFormat = "%s:%s@tcp(%s:3306)/%s?parseTime=True&loc=Local"
)
