package config

import (
    "fmt"
    "log"
    "os"

    "shopping-cart-api/models"

    "gorm.io/driver/mysql"
    "gorm.io/driver/postgres"
    "gorm.io/driver/sqlite"
    "gorm.io/gorm"
    "gorm.io/gorm/logger"
)

var DB *gorm.DB

func ConnectDatabase() {
    var err error
    var dsn string

    dbType := os.Getenv("DB_TYPE")
    if dbType == "" {
        dbType = "mysql"
    }

    switch dbType {
    case "postgres":
        dsn = fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
            os.Getenv("DB_HOST"),
            os.Getenv("DB_USER"),
            os.Getenv("DB_PASSWORD"),
            os.Getenv("DB_NAME"),
            os.Getenv("DB_PORT"),
        )
        DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
            Logger: logger.Default.LogMode(logger.Info),
        })

    case "sqlite":
        DB, err = gorm.Open(sqlite.Open("shopping_cart.db"), &gorm.Config{
            Logger: logger.Default.LogMode(logger.Info),
        })

    default: // mysql
        dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
            os.Getenv("DB_USER"),
            os.Getenv("DB_PASSWORD"),
            os.Getenv("DB_HOST"),
            os.Getenv("DB_PORT"),
            os.Getenv("DB_NAME"),
        )
        DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
            Logger: logger.Default.LogMode(logger.Info),
        })
    }

    if err != nil {
        log.Fatal("Failed to connect to database:", err)
    }

    log.Println("Database connected successfully!")

    // Auto Migrate - Updated to use Item instead of Product
    err = DB.AutoMigrate(
        &models.User{},
        &models.Item{},
        &models.Cart{},
        &models.Order{},
        &models.OrderItem{},
    )

    if err != nil {
        log.Fatal("Failed to migrate database:", err)
    }

    log.Println("Database migration completed!")
}