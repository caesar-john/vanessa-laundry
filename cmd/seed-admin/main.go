package main

import (
 "database/sql"
 "fmt"
 "log"
 "os"

 _ "github.com/go-sql-driver/mysql"
 "golang.org/x/crypto/bcrypt"
)

func main() {
 dsn, username, password, name := os.Getenv("DB_DSN"), os.Getenv("ADMIN_USERNAME"), os.Getenv("ADMIN_PASSWORD"), os.Getenv("ADMIN_NAME")
 if dsn=="" || username=="" || password=="" { log.Fatal("Atur DB_DSN, ADMIN_USERNAME, dan ADMIN_PASSWORD") }
 if name=="" { name="Pemilik Vanessa Laundry" }
 hash,err:=bcrypt.GenerateFromPassword([]byte(password),bcrypt.DefaultCost); if err!=nil { log.Fatal(err) }
 db,err:=sql.Open("mysql",dsn); if err!=nil { log.Fatal(err) }; defer db.Close()
 _,err=db.Exec("INSERT INTO pengguna(nama,username,password_hash,peran) VALUES(?,?,?,'Pemilik') ON DUPLICATE KEY UPDATE nama=VALUES(nama),password_hash=VALUES(password_hash)",name,username,string(hash)); if err!=nil { log.Fatal(err) }
 fmt.Println("Akun pemilik berhasil dibuat/diperbarui.")
}
