package database

import (
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func ConnectDb() (*gorm.DB, error) {
	dsn := "root:@tcp(127.0.0.1:3306)/hospital?parseTime=true"
	Mydb, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		fmt.Printf("failed to connect to mysql database")
		return Mydb, err
	}
	return Mydb, nil
}
