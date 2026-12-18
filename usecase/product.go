package usecase

import (
	"errors"
	"math"
	"mime/multipart"
	"shoego/domain"
	"shoego/helper"
	"shoego/models"
	"shoego/repository"
	"strconv"
	"time"

	"gorm.io/gorm"
)

// admin product

func AddProduct(req models.AddProductRequest, files []*multipart.FileHeader) error {
	if len(files) < 3 {
		return errors.New("minimum 3 images required")
	}

	category, err := repository.GetCategoryByID(req.CategoryID)
	if err != nil {
		return errors.New("category not found")
	}

	if !category.IsListed {
		return errors.New("category is not listed")
	}

	product := &domain.Product{
		Name:        req.Name,
		Description: req.Description,
		BrandID:     req.BrandID,
		SKU:         req.SKU,
		Price:       req.Price,
		Stock:       req.Stock,
		CategoryID:  req.CategoryID,
		IsListed:    true,
	}

	err = repository.CreateProduct(product)
	if err != nil {
		return err
	}

	var images []domain.ProductImage

	for _, file := range files {
		path, err := helper.SaveProductImage(file, "./images")
		if err != nil {
			return err
		}

		images = append(images, domain.ProductImage{
			ProductID: product.ID,
			ImageURL:  path,
		})
	}

	return repository.CreateProductImages(images)
}

func EditProduct(productID uint, updates map[string]interface{}, files []*multipart.FileHeader) error {

	product, err := repository.GetProductByID(productID)
	if err != nil {
		return err
	}

	if len(updates) > 0 {
		err = repository.UpdateProduct(productID, updates)
		if err != nil {
			return err
		}
	}

	if len(files) > 0 {

		for _, img := range product.Images {
			helper.DeleteFileIfExists(img.ImageURL)
		}

		err = repository.DeleteProductImages(productID)
		if err != nil {
			return err
		}

		var images []domain.ProductImage

		for _, file := range files {

			path, err := helper.SaveProductImage(file, "./images")
			if err != nil {
				return err
			}

			images = append(images, domain.ProductImage{
				ProductID: productID,
				ImageURL:  path,
			})
		}

		err = repository.CreateProductImages(images)
		if err != nil {
			return err
		}
	}

	return nil
}

func DeleteProduct(id uint) error {
	return repository.SoftDeleteProduct(id)
}

func GetProducts(pageStr, limitStr string) (*models.ProductListResponse, error) {

	page := 1
	limit := 10

	if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
		page = p
	}

	if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
		limit = l
	}

	offset := (page - 1) * limit

	products, err := repository.GetProducts(limit, offset)
	if err != nil {
		return nil, err
	}

	totalCount, err := repository.CountProducts()
	if err != nil {
		return nil, err
	}
	totalPages := int(math.Ceil(float64(totalCount) / float64(limit)))

	var resp []models.ProductResponse

	for _, p := range products {

		var images []string
		for _, img := range p.Images {
			images = append(images, img.ImageURL)
		}

		resp = append(resp, models.ProductResponse{
			ID:          p.ID,
			Name:        p.Name,
			Description: p.Description,
			BrandID:     p.BrandID,
			SKU:         p.SKU,
			Price:       p.Price,
			Stock:       p.Stock,
			CategoryID:  p.CategoryID,
			IsListed:    p.IsListed,
			Images:      images,
		})
	}

	return &models.ProductListResponse{
		Products:   resp,
		Page:       page,
		Limit:      limit,
		TotalCount: totalCount,
		TotalPages: totalPages,
	}, nil
}

// product variants
func AddVariants(productID uint, req models.AddVariantsRequest) error {

	if !repository.ProductExists(productID) {
		return errors.New("product not found")
	}

	if len(req.Variants) == 0 {
		return errors.New("variants required")
	}

	var variants []domain.ProductVariant

	for _, v := range req.Variants {

		if v.Size == "" {
			return errors.New("size required")
		}

		if v.Stock < 0 {
			return errors.New("invalid stock")
		}

		variants = append(variants, domain.ProductVariant{
			ProductID: productID,
			Size:      v.Size,
			SKU:       v.SKU,
			Stock:     v.Stock,
		})
	}

	return repository.CreateProductVariants(variants)
}
func GetVariants(productID uint) ([]models.VariantResponse, error) {

	variants, err := repository.GetVariantsByProductID(productID)
	if err != nil {
		return nil, err
	}

	var response []models.VariantResponse

	for _, v := range variants {

		response = append(response, models.VariantResponse{
			ID:        v.ID,
			ProductID: v.ProductID,
			SKU:       v.SKU,
			Stock:     v.Stock,
		})
	}

	return response, nil
}

func EditVariant(variantID uint, data map[string]interface{}) error {

	return repository.UpdateVariant(
		variantID,
		data,
	)
}
func DeleteVariant(variantID uint) error {

	return repository.DeleteVariant(
		variantID,
	)
}

//admin category managent

func AddCategory(data models.AddCategory) error {
	category, err := repository.GetCategoryByNameUnscoped(data.Name)

	if err == nil {

		// Restore the category if it was soft deleted.
		if category.DeletedAt.Valid {
			return repository.RestoreCategory(
				category.ID,
				data.Description,
			)
		}

	
		return errors.New("category already exists")
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	// Create a completely new category.
	newCategory := domain.Category{
		Name:        data.Name,
		Description: data.Description,
	}

	return repository.CreateCategory(&newCategory)
}

func EditCategory(id uint, data models.UpdateCategory) error {
	category, err := repository.GetCategoryByID(id)

	if err != nil {
		return errors.New("category not found")
	}

	exists, err := repository.CheckCategoryExistsForUpdate(data.Name, id)

	if err != nil {
		return err
	}

	if exists {
		return errors.New("category already exists")
	}

	category.Name = data.Name
	category.Description = data.Description

	return repository.UpdateCategory(category)
}
func DeleteCategory(id uint) error {
	_, err := repository.GetCategoryByID(id)
	if err != nil {
		return errors.New("category not found")
	}

	return repository.SoftDeleteCategory(id)
}

func GetCategories(search string, page, limit int) (map[string]interface{}, error) {
	categories, total, err := repository.ListCategories(search, page, limit)
	if err != nil {
		return nil, err
	}

	var responseData []models.CategoryResponse

	for _, category := range categories {
		responseData = append(responseData, models.CategoryResponse{
			ID:          category.ID,
			Name:        category.Name,
			Description: category.Description,
			IsListed:    category.IsListed,
		})
	}

	return map[string]interface{}{
		"data":  responseData,
		"total": total,
		"page":  page,
		"limit": limit,
	}, nil
}

//user product

func GetUserProducts(query models.UserProductQuery) (*models.UserProductListResponse, error) {
	if query.Page <= 0 {
		query.Page = 1
	}

	if query.Limit <= 0 {
		query.Limit = 10
	}

	products, totalCount, err := repository.GetUserProducts(query)
	if err != nil {
		return nil, err
	}

	var resp []models.UserProductResponse

	for _, p := range products {
		var images []string
		for _, img := range p.Images {
			images = append(images, img.ImageURL)
		}
		bestOffer := 0.0
		now := time.Now()

		for _, offer := range p.ProductOffers {

			if offer.IsActive &&
				now.After(offer.StartDate) &&
				now.Before(offer.EndDate) {

				if offer.DiscountPercentage > bestOffer {
					bestOffer = offer.DiscountPercentage
				}
			}
		}

		categoryOffer, err := repository.GetActiveCategoryOffer(p.CategoryID)

		if err == nil {

			if categoryOffer.DiscountPercentage > bestOffer {

				bestOffer = categoryOffer.DiscountPercentage
			}
		}

		discountedPrice := p.Price

		if bestOffer > 0 {
			discountedPrice =
				p.Price - (p.Price * bestOffer / 100)
		}

		resp = append(resp, models.UserProductResponse{
			ID:              p.ID,
			Name:            p.Name,
			Description:     p.Description,
			BrandID:         p.BrandID,
			SKU:             p.SKU,
			Price:           p.Price,
			DiscountedPrice: discountedPrice,
			OfferPercentage: bestOffer,

			Stock:      p.Stock,
			CategoryID: p.CategoryID,
			IsListed:   p.IsListed,
			Images:     images,
		})

	}

	totalPages := int(math.Ceil(float64(totalCount) / float64(query.Limit)))

	return &models.UserProductListResponse{
		Products:   resp,
		Page:       query.Page,
		Limit:      query.Limit,
		TotalCount: totalCount,
		TotalPages: totalPages,
	}, nil
}

func GetUserProductDetails(productID uint) (*models.UserProductDetailResponse, error) {
	product, err := repository.GetUserProductDetails(productID)
	if err != nil {
		return nil, errors.New("product unavailable or blocked")
	}

	var images []string
	for _, img := range product.Images {
		images = append(images, img.ImageURL)
	}
	var variants []models.UserVariantResponse

	for _, v := range product.Variants {

		variants = append(variants, models.UserVariantResponse{
			ID:    v.ID,
			Size:  v.Size,
			SKU:   v.SKU,
			Stock: v.Stock,
		})
	}

	status := "available"
	if product.Stock <= 0 {
		status = "out_of_stock"
	}

	discountedPrice := product.Price

	offerPercentage := 0.0
	offerName := ""

	offer, err := repository.GetActiveProductOffer(product.ID)

	if err == nil {

		offerPercentage = offer.DiscountPercentage
		offerName = offer.OfferName
	}

	categoryOffer, err := repository.GetActiveCategoryOffer(product.CategoryID)

	if err == nil {

		if categoryOffer.DiscountPercentage > offerPercentage {

			offerPercentage = categoryOffer.DiscountPercentage
			offerName = categoryOffer.OfferName
		}
	}

	if offerPercentage > 0 {

		discountedPrice = product.Price - (product.Price*offerPercentage)/100
	}

	related, err := repository.GetRelatedUserProducts(product.CategoryID, product.ID, 4)
	if err != nil {
		return nil, err
	}

	//related product images
	var relatedProducts []models.UserProductResponse
	for _, p := range related {
		var relImages []string
		for _, img := range p.Images {
			relImages = append(relImages, img.ImageURL)
		}
		relatedDiscountedPrice := p.Price

		bestOffer := 0.0

		productOffer, err := repository.GetActiveProductOffer(p.ID)

		if err == nil {

			bestOffer = productOffer.DiscountPercentage
		}

		categoryOffer, err := repository.GetActiveCategoryOffer(p.CategoryID)

		if err == nil {

			if categoryOffer.DiscountPercentage > bestOffer {

				bestOffer = categoryOffer.DiscountPercentage
			}
		}

		if bestOffer > 0 {

			relatedDiscountedPrice = p.Price - (p.Price*bestOffer)/100
		}

		relatedProducts = append(relatedProducts, models.UserProductResponse{
			ID:              p.ID,
			Name:            p.Name,
			Description:     p.Description,
			BrandID:         p.BrandID,
			SKU:             p.SKU,
			Price:           p.Price,
			DiscountedPrice: relatedDiscountedPrice,
			Stock:           p.Stock,
			CategoryID:      p.CategoryID,
			IsListed:        p.IsListed,
			Images:          relImages,
		})
	}

	Reviews := []models.ReviewResponse{
		{
			UserName: "ammu",
			Comment:  "Great product, very comfortable!",
			Rating:   4.5,
		},
		{
			UserName: "das",
			Comment:  "Good value for money, but the color faded after a few washes.",
			Rating:   3.0,
		},
	}

	return &models.UserProductDetailResponse{
		ID:              product.ID,
		Name:            product.Name,
		Description:     product.Description,
		BrandID:         product.BrandID,
		SKU:             product.SKU,
		Price:           product.Price,
		DiscountedPrice: discountedPrice,
		OfferPercentage: offerPercentage,
		OfferName:       offerName,
		Rating:          4.2,
		Stock:           product.Stock,
		CategoryID:      product.CategoryID,
		CategoryName:    product.Category.Name,
		IsListed:        product.IsListed,
		Images:          images,
		Variants:        variants,
		Status:          status,
		Breadcrumbs: []string{
			"Home",
			"Products",
			product.Category.Name,
			product.Name,
		},

		Highlights: []string{
			"Comfortable for daily wear",
			"Stylish design",
		},
		Reviews:         Reviews,
		RelatedProducts: relatedProducts,
	}, nil
}

func ValidateUserProductAvailability(productID uint) error {
	product, err := repository.GetUserProductDetails(productID)
	if err != nil {
		return errors.New("product unavailable or blocked")
	}

	if product.Stock <= 0 {
		return errors.New("product is out of stock")
	}

	return nil
}

// user category
func GetUserCategories(search string) ([]models.UserCategoryResponse, error) {
	categories, err := repository.GetUserCategories(search)
	if err != nil {
		return nil, err
	}

	var resp []models.UserCategoryResponse
	for _, c := range categories {
		resp = append(resp, models.UserCategoryResponse{
			ID:   c.ID,
			Name: c.Name,
		})
	}

	return resp, nil
}
