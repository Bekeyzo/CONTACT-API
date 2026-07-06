package handlers

import (
	"net/http"
	"strconv"

	"contact-book/db"
	"contact-book/models"

	"github.com/labstack/echo/v4"
)

func GetContacts(c echo.Context) error {
	userID := c.Get("user_id").(int)

	rows, err := db.DB.Query(
		"SELECT id, user_id, name, phone, email, created_at FROM contacts WHERE user_id = $1",
		userID,
	)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to fetch contacts"})
	}
	defer rows.Close()

	var contacts []models.Contact
	for rows.Next() {
		var contact models.Contact
		rows.Scan(&contact.ID, &contact.UserID, &contact.Name, &contact.Phone, &contact.Email, &contact.CreatedAt)
		contacts = append(contacts, contact)
	}

	return c.JSON(http.StatusOK, contacts)
}

func CreateContact(c echo.Context) error {
	userID := c.Get("user_id").(int)

	var contact models.Contact
	if err := c.Bind(&contact); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	err := db.DB.QueryRow(
		"INSERT INTO contacts (user_id, name, phone, email) VALUES ($1, $2, $3, $4) RETURNING id, created_at",
		userID, contact.Name, contact.Phone, contact.Email,
	).Scan(&contact.ID, &contact.CreatedAt)

	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to create contact"})
	}

	contact.UserID = userID
	return c.JSON(http.StatusCreated, contact)
}

func GetContact(c echo.Context) error {
	userID := c.Get("user_id").(int)
	id := c.Param("id")

	contactID, err := strconv.Atoi(id)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid contact ID"})
	}

	var contact models.Contact
	err = db.DB.QueryRow(
		"SELECT id, user_id, name, phone, email, created_at FROM contacts WHERE id = $1 AND user_id = $2",
		contactID, userID,
	).Scan(&contact.ID, &contact.UserID, &contact.Name, &contact.Phone, &contact.Email, &contact.CreatedAt)

	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Contact not found"})
	}

	return c.JSON(http.StatusOK, contact)
}

func UpdateContact(c echo.Context) error {
	userID := c.Get("user_id").(int)
	id := c.Param("id")

	contactID, err := strconv.Atoi(id)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid contact ID"})
	}

	var contact models.Contact
	if err := c.Bind(&contact); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	err = db.DB.QueryRow(
		"UPDATE contacts SET name = $1, phone = $2, email = $3 WHERE id = $4 AND user_id = $5 RETURNING id, user_id, name, phone, email, created_at",
		contact.Name, contact.Phone, contact.Email, contactID, userID,
	).Scan(&contact.ID, &contact.UserID, &contact.Name, &contact.Phone, &contact.Email, &contact.CreatedAt)

	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Contact not found"})
	}

	return c.JSON(http.StatusOK, contact)
}

func DeleteContact(c echo.Context) error {
	userID := c.Get("user_id").(int)
	id := c.Param("id")

	contactID, err := strconv.Atoi(id)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid contact ID"})
	}

	result, err := db.DB.Exec(
		"DELETE FROM contacts WHERE id = $1 AND user_id = $2",
		contactID, userID,
	)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to delete contact"})
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Contact not found"})
	}

	return c.NoContent(http.StatusNoContent)
}
