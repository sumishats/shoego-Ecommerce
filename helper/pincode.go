package helper

import "regexp"

var pincodeRegex = regexp.MustCompile(`^[1-9][0-9]{5}$`)

func IsValidPincode(pincode string) bool {
	return pincodeRegex.MatchString(pincode)
}