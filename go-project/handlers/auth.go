package handlers

import (
	"database/sql"
	"fmt"
	"go-project/logging"
	"go-project/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// Show the registration page
func RegisterPageHandler(c *gin.Context) {
	user := getUserFromCookies(c)
	c.HTML(http.StatusOK, "register.html", gin.H{"Title": "Register", "User": user})
}

// Handle registration form submission
func RegisterHandler(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")
	role := c.PostForm("role")
	logging.Logger.Println("username:", username)
	logging.Logger.Println("password:", password)
	logging.Logger.Println("role:", role)

	if username == "" || password == "" || role == "" {
		c.HTML(http.StatusBadRequest, "register.html", gin.H{"Title": "Register", "Error": "All fields are required."})
		return
	}

	// Hash the password
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "register.html", gin.H{"Title": "Register", "Error": "Server error."})
		return
	}

	// Insert user into DB
	res, err := db.Exec("INSERT INTO users (username, password_hash, role) VALUES (?, ?, ?)", username, string(hash), role)
	if err != nil {
		if models.IsUniqueConstraintError(err) {
			c.HTML(http.StatusBadRequest, "register.html", gin.H{"Title": "Register", "Error": "Username already exists."})
			return
		}
		c.HTML(http.StatusInternalServerError, "register.html", gin.H{"Title": "Register", "Error": "Server error."})
		return
	}

	userID, _ := res.LastInsertId()

	c.SetCookie("user_id", fmt.Sprintf("%d", userID), 3600, "/", "", false, true)
	c.SetCookie("user_role", role, 3600, "/", "", false, true)
	c.Redirect(http.StatusSeeOther, "/login")
}

// Show the login page
func LoginPageHandler(c *gin.Context) {
	user := getUserFromCookies(c)
	c.HTML(http.StatusOK, "login.html", gin.H{"Title": "Login", "User": user})
}

// Handle login form submission
func LoginHandler(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")

	var user models.User
	err := db.QueryRow("SELECT id, username, password_hash, role FROM users WHERE username = ?", username).Scan(&user.ID, &user.Username, &user.PasswordHash, &user.Role)
	if err != nil {
		if err == sql.ErrNoRows {
			c.HTML(http.StatusUnauthorized, "login.html", gin.H{"Title": "Login", "Error": "Invalid credentials."})
			return
		}
		c.HTML(http.StatusInternalServerError, "login.html", gin.H{"Title": "Login", "Error": "Server error."})
		return
	}

	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		c.HTML(http.StatusUnauthorized, "login.html", gin.H{"Title": "Login", "Error": "Invalid credentials."})
		return
	}

	c.SetCookie("user_id", fmt.Sprintf("%d", user.ID), 3600, "/", "", false, true)
	c.SetCookie("user_role", user.Role, 3600, "/", "", false, true)
	c.Redirect(http.StatusSeeOther, "/")
}

// Handle logout
func LogoutHandler(c *gin.Context) {
	c.SetCookie("user_id", "", -1, "/", "", false, true)
	c.SetCookie("user_role", "", -1, "/", "", false, true)
	c.Redirect(http.StatusSeeOther, "/login")
}
