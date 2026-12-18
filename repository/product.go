package repository

import (
	"errors"
	"shoego/database"
	"shoego/domain"
	"shoego/models"
	"strings"
)

//admin product

func CreateProduct(product *domain.Product) error {
	return database.DB.Create(product).Error
}

func CreateProductImages(images []domain.ProductImage) error {
	return database.DB.Create(&images).Error
}

func GetProductByID(productID uint) (*domain.Product, error) {
	var product domain.Product
	err := database.DB.Preload("Images").First(&product, productID).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

func GetProducts(limit int, offset int) ([]domain.Product, error) {
	var products []domain.Product

	err := database.DB.Preload("Images").Order("created_at desc").Limit(limit).Offset(offset).Find(&products).Error

	if err != nil {
		return nil, err
	}

	return products, nil
}

// product variants
func CreateProductVariants(variants []domain.ProductVariant) error {
	return database.DB.Create(&variants).Error
}

func GetVariantsByProductID(productID uint) ([]domain.ProductVariant, error) {

	var variants []domain.ProductVariant

	err := database.DB.
		Where("product_id = ?", productID).
		Find(&variants).Error

	return variants, err
}
func ProductExists(productID uint) bool {

	var count int64

	database.DB.Model(&domain.Product{}).Where("id = ?", productID).Count(&count)

	return count > 0
}
func UpdateVariant(variantID uint, data map[string]interface{}) error {

	result := database.DB.
		Model(&domain.ProductVariant{}).
		Where("id = ?", variantID).
		Updates(data)

	if result.RowsAffected == 0 {
		return errors.New("variant not found")
	}

	return result.Error
}
func DeleteVariant(variantID uint) error {

	result := database.DB.
		Delete(&domain.ProductVariant{}, variantID)

	if result.RowsAffected == 0 {
		return errors.New("variant not found")
	}

	return result.Error
}

func CountProducts() (int64, error) {
	var count int64
	err := database.DB.Model(&domain.Product{}).Count(&count).Error
	if err != nil {
		return 0, err
	}

	return count, nil
}

func UpdateProduct(productID uint, data map[string]interface{}) error {
	return database.DB.Model(&domain.Product{}).Where("id = ?", productID).Updates(data).Error
}

// dlt old images of the product and insert new images
func DeleteProductImages(productID uint) error {
	return database.DB.Where("product_id = ?", productID).Delete(&domain.ProductImage{}).Error
}

func SoftDeleteProduct(productID uint) error {
	return database.DB.Delete(&domain.Product{}, productID).Error
}

//admin category management

func CreateCategory(category *domain.Category) error {
	return database.DB.Create(category).Error
}

func GetCategoryByID(id uint) (*domain.Category, error) {
	var category domain.Category
	err := database.DB.First(&category, id).Error
	return &category, err
}

func UpdateCategory(category *domain.Category) error {
	return database.DB.Save(category).Error
}

func SoftDeleteCategory(id uint) error {
	return database.DB.Delete(&domain.Category{}, id).Error
}

func IsCategoryExists(name string) (bool, error) {
    var count int64

    err := database.DB.Unscoped().
        Model(&domain.Category{}).
        Where("LOWER(name) = LOWER(?)", name).
        Count(&count).Error

    return count > 0, err
}

func GetCategoryByNameUnscoped(name string) (*domain.Category, error) {
    var category domain.Category

    err := database.DB.Unscoped().
        Where("LOWER(name) = LOWER(?)", name).
        First(&category).Error

    if err != nil {
        return nil, err
    }

    return &category, nil
}

func RestoreCategory(id uint, description string) error {
    result := database.DB.Unscoped().
        Model(&domain.Category{}).
        Where("id = ? AND deleted_at IS NOT NULL", id).
        Updates(map[string]interface{}{
            "deleted_at":  nil,
            "is_listed":   true,
            "description": description,
        })

    if result.Error != nil {
        return result.Error
    }

    if result.RowsAffected == 0 {
        return errors.New("deleted category not found")
    }

    return nil
}

func CheckCategoryExistsForUpdate(name string, id uint) (bool, error) {
    var count int64

    err := database.DB.Unscoped().
        Model(&domain.Category{}).
        Where("LOWER(name) = LOWER(?) AND id != ?", name, id).
        Count(&count).Error

    return count > 0, err
}

func ListCategories(search string, page, limit int) ([]domain.Category, int64, error) {
	var categories []domain.Category
	var total int64

	query := database.DB.Model(&domain.Category{})

	if search != "" {
		query = query.Where("LOWER(name) LIKE LOWER(?)", "%"+search+"%")
	}

	query.Count(&total)

	offset := (page - 1) * limit

	//fetch data with desc order and pagination
	err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&categories).Error

	return categories, total, err
}

//user product

func GetUserProducts(query models.UserProductQuery) ([]domain.Product, int64, error) {
	var products []domain.Product
	var totalCount int64

	db := database.DB.Model(&domain.Product{}).Preload("Images").Preload("ProductOffers").Preload("Category.CategoryOffers").Joins("JOIN categories ON categories.id = products.category_id").
	Where(
		"products.is_listed = ? AND categories.is_listed = ? AND categories.deleted_at IS NULL",true, true,
	)

	if strings.TrimSpace(query.Search) != "" {
		searchValue := "%" + strings.TrimSpace(query.Search) + "%"
		db = db.Where("LOWER(products.name) LIKE LOWER(?)", searchValue)
	}

	if query.CategoryID > 0 {
		db = db.Where("products.category_id = ?", query.CategoryID)
	}
	
	if query.BrandID > 0 {
		db = db.Where("products.brand_id = ?", query.BrandID)
	}
	
	if query.MinPrice > 0 {
		db = db.Where("products.price >= ?", query.MinPrice)
	}
	
	if query.MaxPrice > 0 {
		db = db.Where("products.price <= ?", query.MaxPrice)
	}

	switch query.Sort {
	case "asc":
		db = db.Order("products.id ASC")
	case "price_asc":
		db = db.Order("products.price ASC")
	case "price_desc":
		db = db.Order("products.price DESC")
	case "name_asc":
		db = db.Order("products.name ASC")
	case "name_desc":
		db = db.Order("products.name DESC")
	case "new_arrivals":
		db = db.Order("products.created_at DESC")
	default:
		db = db.Order("products.created_at DESC")
	}

	//count total page
	if err := db.Count(&totalCount).Error; err != nil {
		return nil, 0, err
	}

	offset := (query.Page - 1) * query.Limit

	if err := db.Offset(offset).Limit(query.Limit).Find(&products).Error; err != nil {
		return nil, 0, err
	}

	return products, totalCount, nil
}
func GetUserProductDetails(productID uint) (*domain.Product, error) {
    var product domain.Product

    err := database.DB.Model(&domain.Product{}).
        Preload("Images").
        Preload("Category").
        Preload("Variants").
        Joins("JOIN categories ON categories.id = products.category_id").
        Where(
            "products.id = ? AND products.is_listed = ? AND categories.is_listed = ? AND categories.deleted_at IS NULL",
            productID, true, true,
        ).
        First(&product).Error

    if err != nil {
        return nil, err
    }

    return &product, nil
}

func GetRelatedUserProducts(categoryID uint, productID uint, limit int) ([]domain.Product, error) {
    var products []domain.Product

    err := database.DB.Model(&domain.Product{}).
        Preload("Images").
        Joins("JOIN categories ON categories.id = products.category_id").
        Where(
            "products.category_id = ? AND products.id != ? AND products.is_listed = ? AND categories.is_listed = ? AND categories.deleted_at IS NULL",
            categoryID, productID, true, true,
        ).
        Order("products.created_at DESC").
        Limit(limit).
        Find(&products).Error

    if err != nil {
        return nil, err
    }

    return products, nil
}

//user category

func GetUserCategories(search string) ([]domain.Category, error) {
	var categories []domain.Category

	db := database.DB.Model(&domain.Category{}).Where("is_listed = ?", true)

	if strings.TrimSpace(search) != "" {
		searchValue := "%" + strings.TrimSpace(search) + "%"
		db = db.Where("LOWER(name) LIKE LOWER(?)", searchValue)
	}
	err := db.Order("categories.name ASC").Find(&categories).Error

	if err != nil {
		return nil, err
	}

	return categories, nil
}
func GetVariantByID(id uint) (*domain.ProductVariant, error) {

	var variant domain.ProductVariant

	err := database.DB.
		First(&variant, id).
		Error

	if err != nil {
		return nil, err
	}

	return &variant, nil
}