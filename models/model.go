package models

import (
	"go-graphql-gorm-crud/graph/model"

	"gorm.io/gorm"
)

func UsersList(db *gorm.DB) ([]*model.User, error) {

	var users []model.User

	err := db.Where("is_deleted=0").Find(&users).Error
	if err != nil {
		return nil, err
	}

	var result []*model.User

	for i := range users {
		result = append(result, &users[i])
	}

	return result, nil
}

func GetUserById(id int, db *gorm.DB) (*model.User, error) {

	var user model.User
	err := db.Where("id=? and is_deleted=0", id).First(&user).Error
	if err != nil {
		return nil, err
	}

	return &user, nil

}
