package repositories

import (
	"nebulynx-dex-be/internal/shared/models"
	"nebulynx-dex-be/pkg/database"
)

type UserRepository struct {
	db *database.Database
}

func NewUserRepository(db *database.Database) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (r *UserRepository) FindAll() ([]models.User, error) {
	var users []models.User
	err := r.db.GetDB().Select(&users, "SELECT * FROM users ORDER BY created_at DESC")
	if err != nil {
		return nil, err
	}
	return users, nil
}

func (r *UserRepository) FindByID(id int) (*models.User, error) {
	var user models.User
	err := r.db.GetDB().Get(&user, "SELECT * FROM users WHERE id = $1", id)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) FindByEmail(email string) (*models.User, error) {
	var user models.User
	err := r.db.GetDB().Get(&user, "SELECT * FROM users WHERE email = $1", email)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) Create(user *models.User) (*models.User, error) {
	query := `
		INSERT INTO users (email, name, created_at, updated_at) 
		VALUES ($1, $2, $3, $4) 
		RETURNING id`
	
	err := r.db.GetDB().QueryRow(
		query, 
		user.Email, 
		user.Name, 
		user.CreatedAt, 
		user.UpdatedAt,
	).Scan(&user.ID)
	
	if err != nil {
		return nil, err
	}
	
	return user, nil
}

func (r *UserRepository) Update(id int, user *models.User) (*models.User, error) {
	query := `
		UPDATE users 
		SET email = $1, name = $2, updated_at = $3 
		WHERE id = $4`
	
	_, err := r.db.GetDB().Exec(query, user.Email, user.Name, user.UpdatedAt, id)
	if err != nil {
		return nil, err
	}
	
	// Fetch updated user
	return r.FindByID(id)
}

func (r *UserRepository) Delete(id int) error {
	query := "DELETE FROM users WHERE id = $1"
	_, err := r.db.GetDB().Exec(query, id)
	return err
}
