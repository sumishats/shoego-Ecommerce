package usecase

import (
	"errors"
	"log"
	"net/mail"
	"shoego/domain"
	"shoego/helper"
	"shoego/models"
	"shoego/repository"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func UsersignUp(user models.SignupDetail) error {
	// check email already exists
	existingUser, err := repository.CheckingEmailValidation(user.Email)
	if err != nil {
		return err
	}
	if existingUser != nil {
		return errors.New("email already exists")
	}
	existingOTP, err := repository.CheckExistingOTP(user.Email)
	if err != nil {
		return err
	}
	if existingOTP != nil {
		return errors.New("OTP already sent. Please wait until it expires")
	}

	hashedPassword, err := helper.PasswordHashing(user.Password)
	if err != nil {
		return err
	}

	otp := helper.GenerateOTP()
	expiry := time.Now().Add(2 * time.Minute)

	otpData := domain.OTPVerification{
		Email:        user.Email,
		Name:         user.Name,
		Phone:        user.Phone,
		Password:     hashedPassword,
		ReferralCode: user.ReferralCode,
		OTP:          otp,
		Type:         "signup",
		ExpiresAt:    expiry,
	}

	err = repository.SaveOTPFull(otpData)
	if err != nil {

		log.Println("OTP save error", err)
		return err
	}
	err = helper.SendOTPEmail(user.Email, otp)
	if err != nil {
		return err
	}

	log.Println("OTP sent", otp)
	return nil
}

func UserLogged(user models.UserLogin) (*models.TokenUser, error) {

	_, err := mail.ParseAddress(user.Email)
	if err != nil {
		return nil, errors.New("email should be in correct format")
	}

	// Fetch user details from database
	userDetails, err := repository.FindUserDetailByEmail(user)
	if err != nil {
		return nil, err
	}

	if userDetails.ID == 0 {
		return nil, models.ErrEmailNotFound
	}

	// Verify password
	err = bcrypt.CompareHashAndPassword(
		[]byte(userDetails.Password),
		[]byte(user.Password),
	)

	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	// NEW: Check whether the user is blocked
	if userDetails.Blocked {
		return nil, models.ErrUserBlocked
	}

	userResp := models.SignupDetailResponse{
		ID:    int(userDetails.ID),
		Name:  userDetails.Name,
		Email: userDetails.Email,
		Phone: userDetails.Phone,
	}

	// Generate access token
	accessToken, err := helper.GenerateAccessToken(userResp)
	if err != nil {
		return nil, errors.New("could not create access token")
	}

	// Generate refresh token
	refreshToken, err := helper.GenerateRefreshToken(userResp)
	if err != nil {
		return nil, errors.New("could not create refresh token")
	}

	return &models.TokenUser{
		User:         userResp,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}
// func UserLogged(user models.UserLogin) (*models.TokenUser, error) {

// 	_, err := mail.ParseAddress(user.Email)
// 	if err != nil {
// 		return &models.TokenUser{}, errors.New("EMAIL SHOULD BE CORRECT FORMAT")
// 	}


// 	userDetails, err := repository.FindUserDetailByEmail(user)
// 	if err != nil {
// 		return &models.TokenUser{}, err
// 	}
// 	if userDetails.ID == 0 {
// 		return &models.TokenUser{}, models.ErrEmailNotFound
// 	}

// 	err = bcrypt.CompareHashAndPassword([]byte(userDetails.Password), []byte(user.Password))
// 	if err != nil {
// 		log.Println("password mismatch")

// 		return &models.TokenUser{}, errors.New("hashed password not matching")
// 	}

// 	userResp := models.SignupDetailResponse{
// 		ID:    int(userDetails.ID),
// 		Name:  userDetails.Name,
// 		Email: userDetails.Email,
// 		Phone: userDetails.Phone,
// 	}

// 	accessToken, err := helper.GenerateAccessToken(userResp)
// 	if err != nil {
// 		return &models.TokenUser{}, errors.New("could not create access token")
// 	}
// 	refreshToken, err := helper.GenerateRefreshToken(userResp)
// 	if err != nil {
// 		return &models.TokenUser{}, errors.New("could not create refresh token")
// 	}

// 	return &models.TokenUser{
// 		User:         userResp,
// 		AccessToken:  accessToken,
// 		RefreshToken: refreshToken,
// 	}, nil
// }

func GetUserProfile(userID uint) (*models.UserProfileResponse, error) {
	user, err := repository.GetUserByID(userID)
	if err != nil {
		return nil, err
	}

	addresses, err := repository.GetAddressesByUserID(userID)
	if err != nil {
		return nil, err
	}

	var addressResp []models.AddressResponse
	for _, addr := range addresses {
		addressResp = append(addressResp, models.AddressResponse{
			ID:        addr.ID,
			Name:      addr.Name,
			Phone:     addr.Phone,
			HouseName: addr.HouseName,
			Street:    addr.Street,
			City:      addr.City,
			State:     addr.State,
			Pincode:   addr.Pincode,
			IsDefault: addr.IsDefault,
		})
	}

	return &models.UserProfileResponse{
		ID:           user.ID,
		Name:         user.Name,
		Email:        user.Email,
		Phone:        user.Phone,
		ProfileImage: user.ProfileImage,
		Addresses:    addressResp,
	}, nil
}

func EditUserProfile(userID uint, req models.EditProfileRequest) error {
	return repository.UpdateUserProfile(userID, req.Name, req.Phone, req.ProfileImage)
}

func ChangePassword(userID uint, req models.ChangePasswordRequest) error {
	user, err := repository.GetUserByID(userID)
	if err != nil {
		return err
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.OldPassword))
	if err != nil {
		return errors.New("old password is incorrect")
	}

	hashedPassword, err := helper.PasswordHashing(req.NewPassword)
	if err != nil {
		return err
	}

	return repository.UpdateUserPassword(userID, hashedPassword)
}

func RequestEmailChange(userID uint, newEmail string) error {

	otp := helper.GenerateOTP()

	err := repository.SaveOTPFull(domain.OTPVerification{
		Email: newEmail,
		OTP:   otp,
		Type:  "email_change",
	})
	if err != nil {
		return err
	}

	return helper.SendOTPEmail(newEmail, otp)
}


func VerifyEmailChange(userID uint, req models.VerifyEmailChangeRequest) error {
	_, err := repository.VerifyOTP(req.NewEmail, req.OTP, "email_change")
	if err != nil {
		return err
	}

	err = repository.UpdateUserEmail(userID, req.NewEmail)
	if err != nil {
		return err
	}

	_ = repository.DeleteOTP(req.NewEmail, "email_change")
	return nil
}

func GetUserAddresses(userID uint) ([]models.AddressResponse, error) {

	addresses, err := repository.GetAddressesByUserID(userID)
	if err != nil {
		return nil, err
	}

	var responseAddresses []models.AddressResponse

	for _, address := range addresses {

		responseAddresses = append(responseAddresses, models.AddressResponse{
			ID:        address.ID,
			Name:      address.Name,
			Phone:     address.Phone,
			HouseName: address.HouseName,
			Street:    address.Street,
			City:      address.City,
			State:     address.State,
			Pincode:   address.Pincode,
			IsDefault: address.IsDefault,
		})
	}

	return responseAddresses, nil
}

func AddUserAddress(userID uint, req models.AddAddressRequest) error {

	if !helper.IsValidPincode(req.Pincode) {
		return errors.New("invalid pincode: must be 6 digits and cannot start with zero")
	}

	if req.IsDefault {
		_ = repository.ClearDefaultAddresses(userID)
	}

	address := domain.Address{
		UserID:    userID,
		Name:      req.Name,
		Phone:     req.Phone,
		HouseName: req.HouseName,
		Street:    req.Street,
		City:      req.City,
		State:     req.State,
		Pincode:   req.Pincode,
		IsDefault: req.IsDefault,
	}

	return repository.AddAddress(address)
}

func EditUserAddress(userID uint, addressID uint, req models.EditAddressRequest) error {
	address, err := repository.GetAddressByID(addressID)
	if err != nil {
		return err
	}

	if address.UserID != userID {
		return errors.New("address does not belong to this user")
	}

	// Validate pincode
	if !helper.IsValidPincode(req.Pincode) {
		return errors.New("invalid pincode: must be 6 digits and cannot start with zero")
	}

	
	if req.IsDefault {
		_ = repository.ClearDefaultAddresses(userID)
	}

	return repository.UpdateAddress(addressID, map[string]interface{}{
		"name":       req.Name,
		"phone":      req.Phone,
		"house_name": req.HouseName,
		"street":     req.Street,
		"city":       req.City,
		"state":      req.State,
		"pincode":    req.Pincode,
		"is_default": req.IsDefault,
	})
}

func DeleteUserAddress(userID uint, addressID uint) error {
	address, err := repository.GetAddressByID(addressID)
	if err != nil {
		return err
	}

	if address.UserID != userID {
		return errors.New("address does not belong to this user")
	}

	return repository.DeleteAddress(addressID)
}

func Logout(authHeader string) error {
	if authHeader == "" {
		return errors.New("authorization header is empty")
	}

	if !strings.HasPrefix(authHeader, "Bearer") {
		return errors.New("invalid authorization format")
	}
	token := strings.TrimPrefix(authHeader, "Bearer ")
	if token == "" {
		return errors.New("token is empty")
	}
	err := repository.SaveBlacklistToken(token)
	if err != nil {
		return err
	}
	return nil
}
