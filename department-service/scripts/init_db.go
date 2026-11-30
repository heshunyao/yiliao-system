package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	// 连接到MySQL服务器（不指定数据库）
	dsn := "root:123456@tcp(localhost:3306)/"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("Failed to connect to MySQL: %v", err)
	}
	defer db.Close()

	// 创建数据库
	query := "CREATE DATABASE IF NOT EXISTS department_service CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"
	_, err = db.Exec(query)
	if err != nil {
		log.Fatalf("Failed to create database: %v", err)
	}

	fmt.Println("Database 'department_service' created successfully!")
}