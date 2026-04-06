package entities

// Product represents a product in the system
type Product struct {
	Id          string `json:"id" gorm:"primaryKey,required,unique"`
	Name        string `json:"name" gorm:"required,not null,size:255,text"`
	Stock       string `json:"stock" gorm:"required,not null,integer"`
	Sold		string `json:"sold" gorm:"required,not null,integer"`
	Price	   float64 `json:"price" gorm:"required,not null"`
	Description string `json:"description" gorm:"required,not null,size:500,text"`
	StoreId     string `json:"store_id" gorm:"required,not null"`
	Store     	Store `json:"store" gorm:"foreignKey:StoreId"`
}
