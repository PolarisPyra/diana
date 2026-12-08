// Package deps pins modules that title packages import, so parallel work
// never has to edit go.mod.
package deps

import (
	_ "github.com/go-sql-driver/mysql"
	_ "github.com/golang-jwt/jwt/v5"
	_ "golang.org/x/crypto/bcrypt"
	_ "google.golang.org/protobuf/proto"
)
