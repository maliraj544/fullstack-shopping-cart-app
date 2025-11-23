🛒 Fullstack Shopping Cart Application

A fully functional shopping cart web application built using Go (Gin) for backend, PostgreSQL for database,
and React (Vite) for the frontend.
This project implements user authentication, product listing, cart management, and order creation with a smooth end-to-end flow.
🚀 Features
👤 User Features

User Signup & Login

Token-based authentication (single session token)

View all items

Add items to cart

Checkout to create orders

View order history

🛠 Backend Features

REST API created with Go Gin

GORM ORM for database operations

Middleware-based token validation

Auto-migrations for database tables

🎨 Frontend Features

Login page

Items page

Add-to-cart functionality

Checkout flow

Alerts for cart items and order history

📌 Tech Stack
Backend

Go 1.x

Gin Web Framework

GORM ORM

PostgreSQL

Frontend

React (Vite)

React Router v6

Fetch API

Tools

Thunder Client / Postman

VS Code

📁 Project Structure
shopping-cart-project/
│
├── Shipping_cart_backend/        # Go backend  
│   ├── main.go  
│   ├── go.mod  
│   └── go.sum  
│
└── shopping-cart-frontend/       # React frontend  
    ├── src/  
    ├── public/  
    ├── package.json  
    └── vite.config.js  

🔌 API Endpoints
👤 User APIs
Method	Endpoint	Description
POST	/users	Create a new user
POST	/users/login	Login user and generate a token
GET	/users	List all users
📦 Item APIs
Method	Endpoint	Description
POST	/items	Create an item
GET	/items	List all items
🛒 Cart APIs

Token required: token: <user_token>

Method	Endpoint	Description
POST	/carts	Add item to cart
GET	/carts	List all carts
📃 Order APIs
Method	Endpoint	Description
POST	/orders	Convert cart into order
GET	/orders	List all orders
🧪 How to Run the Project
1️⃣ Start PostgreSQL

Create database:

CREATE DATABASE shopping;

2️⃣ Run Backend
cd Shipping_cart_backend
go run main.go


Backend runs on:

http://localhost:8080

3️⃣ Run Frontend
cd shopping-cart-frontend
npm install
npm run dev


Frontend runs on:

http://localhost:5173

🖼 Screenshots (Add later)

Login Page

Items List

Add to Cart

Checkout Success

Order History

📄 Assignment Requirements — All Completed

✔ User Signup
✔ Login + Single Token
✔ Add items
✔ Create Cart
✔ Convert Cart to Order
✔ Listing APIs
✔ React Login + Items Page + Cart + Orders
✔ Alerts for all actions
✔ Thunder Client collection (optional)

🙋‍♂️ Author

Aliraj Mansuri
B.Tech CSE
