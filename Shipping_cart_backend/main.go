package main

import (
    "github.com/gin-gonic/gin"
    "github.com/gin-contrib/cors"
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
)

// MODELS ---------------------------------------------------------

type User struct {
    ID       uint   `json:"id" gorm:"primaryKey"`
    Username string `json:"username" gorm:"unique"`
    Password string `json:"password"`
    Token    string `json:"token"`
}

type Item struct {
    ID    uint   `json:"id" gorm:"primaryKey"`
    Name  string `json:"name"`
    Price int    `json:"price"`
}

type Cart struct {
    ID     uint `json:"id" gorm:"primaryKey"`
    UserID uint `json:"user_id"`
}

type CartItem struct {
    ID     uint `json:"id" gorm:"primaryKey"`
    CartID uint `json:"cart_id"`
    ItemID uint `json:"item_id"`
}

type Order struct {
    ID     uint `json:"id" gorm:"primaryKey"`
    UserID uint `json:"user_id"`
}

// GLOBAL DB ------------------------------------------------------

var db *gorm.DB

func main() {

    // Connect to PostgreSQL database
    dsn := "host=localhost user=postgres password='Maliraj544@' dbname=shopping port=5432 sslmode=disable"
    database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
    if err != nil {
        panic("failed to connect to database")
    }
    db = database

    // Auto-migrate all models
    db.AutoMigrate(&User{}, &Item{}, &Cart{}, &CartItem{}, &Order{})

    router := gin.Default()

    // ⭐ ADD CORS HERE ⭐
    router.Use(cors.New(cors.Config{
        AllowOrigins:     []string{"*"},
        AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
        AllowHeaders:     []string{"Origin", "Content-Type", "token"},
        ExposeHeaders:    []string{"Content-Length"},
        AllowCredentials: true,
    }))

    // USER ROUTES
    router.POST("/users", createUser)
    router.GET("/users", listUsers)
    router.POST("/users/login", loginUser)

    // ITEM ROUTES
    router.POST("/items", createItem)
    router.GET("/items", listItems)

    // CART ROUTES (Token required)
    router.POST("/carts", addToCart)
    router.GET("/carts", listCarts)

    // ORDER ROUTES
    router.POST("/orders", createOrder)
    router.GET("/orders", listOrders)

    router.Run(":8080")
}

// HANDLERS ---------------------------------------------------------

func createUser(c *gin.Context) {
    var user User
    c.BindJSON(&user)

    db.Create(&user)
    c.JSON(200, gin.H{"message": "User created", "user": user})
}

func listUsers(c *gin.Context) {
    var users []User
    db.Find(&users)
    c.JSON(200, users)
}

func loginUser(c *gin.Context) {
    var input User
    c.BindJSON(&input)

    var user User
    result := db.Where("username = ? AND password = ?", input.Username, input.Password).First(&user)

    if result.Error != nil {
        c.JSON(401, gin.H{"error": "Invalid username/password"})
        return
    }

    user.Token = "token_" + user.Username
    db.Save(&user)

    c.JSON(200, gin.H{"token": user.Token})
}

func createItem(c *gin.Context) {
    var item Item
    c.BindJSON(&item)
    db.Create(&item)
    c.JSON(200, item)
}

func listItems(c *gin.Context) {
    var items []Item
    db.Find(&items)
    c.JSON(200, items)
}

func addToCart(c *gin.Context) {
    token := c.GetHeader("token")
    if token == "" {
        c.JSON(401, gin.H{"error": "Token required"})
        return
    }

    var user User
    result := db.Where("token = ?", token).First(&user)
    if result.Error != nil {
        c.JSON(401, gin.H{"error": "Invalid token"})
        return
    }

    var cart Cart
    db.FirstOrCreate(&cart, Cart{UserID: user.ID})

    var input CartItem
    c.BindJSON(&input)

    input.CartID = cart.ID
    db.Create(&input)

    c.JSON(200, gin.H{"message": "Item added to cart", "cart_item": input})
}

func listCarts(c *gin.Context) {
    var carts []Cart
    db.Find(&carts)
    c.JSON(200, carts)
}

func createOrder(c *gin.Context) {
    var input struct {
        CartID uint `json:"cart_id"`
    }
    c.BindJSON(&input)

    var cart Cart
    db.First(&cart, input.CartID)

    order := Order{UserID: cart.UserID}
    db.Create(&order)

    c.JSON(200, gin.H{"message": "Order placed", "order": order})
}

func listOrders(c *gin.Context) {
    var orders []Order
    db.Find(&orders)
    c.JSON(200, orders)
}
