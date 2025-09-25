package main

import (
    "gorm.io/driver/sqlite"
    "gorm.io/gorm"
    "log"
    "time"
    "fmt"
)

func main() {
    db, err := gorm.Open(sqlite.Open("demo.db"), &gorm.Config{})
    if err != nil {
        log.Fatal("無法連線資料庫:", err)
    }

    // 自動建表
    if err := db.AutoMigrate(&User{}, &Session{}); err != nil {
        log.Fatal("自動建立資料表失敗:", err)
    }

    // 新增一個使用者與 Session
    user := User{
        Username: "johndoe",
        Password: "password123",
        Role:     "user",
        Sessions: []Session{
            {Token: "abc123", Expires: time.Now().Add(24 * time.Hour)},
        },
    }
    db.Create(&user)
    fmt.Println("✅ 建立使用者:", user.Username)

    // 查詢使用者
    var u User
    db.Preload("Sessions").First(&u, "username = ?", "johndoe")
    fmt.Printf("🔎 查到使用者: %s，Sessions: %v\n", u.Username, u.Sessions[0].Token)

    // 更新角色
    db.Model(&u).Update("role", "admin")
    fmt.Println("⚡ 更新角色為 admin")

    // 刪除使用者
    db.Delete(&u)
    fmt.Println("🗑️ 刪除使用者")
}
