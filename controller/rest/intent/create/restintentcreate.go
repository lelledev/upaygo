package apprestintentcreate

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	appamount "github.com/lelledev/upaygo/amount"
	appcustomer "github.com/lelledev/upaygo/customer"
	apperror "github.com/lelledev/upaygo/error"
	appintentcreate "github.com/lelledev/upaygo/payment/intent/create"
	appsource "github.com/lelledev/upaygo/payment/source"
)

const (
	URL    = "/payment_intents"
	Method = http.MethodPost

	responseTye = "application/json"

	errorParsingParam    = "error during the payload parsing"
	errorParamMissing    = "missing payload mandatory parameters to create a payment intent"
	errorParamAmountType = "error during the amount conversion"
	errorAmountCreation  = "error during the intent amount creation"
	errorIntentEncoding  = "error during the intent encoding: %w"
)

// @Summary Create an intent
// @Description Create an intent that is confirmed and captured in separate calls
// @Tags Intent
// @Accept x-www-form-urlencoded
// @Produce json
// @Param currency formData string true "ISO 4217 currency code, which selects the Stripe keys"
// @Param amount formData int true "Amount in the currency's smallest unit, such as 1099 for 10.99 EUR"
// @Param payment_source formData string true "Stripe PaymentMethod ID (pm_...)"
// @Param customer_reference formData string false "Existing Stripe customer ID (cus_...)"
// @Success 200 {object} apppaymentintent.i
// @Failure 400 {object} apperror.RESTError "Missing or invalid parameter, or a request that Stripe rejects"
// @Failure 402 {object} apperror.RESTError "Card declined"
// @Failure 500 {object} apperror.RESTError "Service error, such as an invalid Stripe key"
// @Failure 502 {object} apperror.RESTError "Stripe error"
// @Failure default {object} apperror.RESTError "Any other 4xx status from Stripe"
// @Router /payment_intents [post]
func Handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", responseTye)

	amount, ps, cus, e := getParams(r)
	if e != nil {
		apperror.WriteJSON(w, e)
		return
	}

	appintent, e := appintentcreate.Create(amount, ps, cus)
	if e != nil {
		apperror.WriteJSON(w, e)
		return
	}

	if e = json.NewEncoder(w).Encode(appintent); e != nil {
		apperror.WriteJSON(w, fmt.Errorf(errorIntentEncoding, e))
	}
}

// Get and transform the payload params into domain structs
func getParams(r *http.Request) (appamount.Amount, appsource.Source, appcustomer.Customer, error) {
	if e := r.ParseForm(); e != nil {
		return nil, nil, nil, apperror.InvalidCause(errorParsingParam, e)
	}

	p := r.Form
	if p.Get("currency") == "" || p.Get("amount") == "" || p.Get("payment_source") == "" {
		return nil, nil, nil, apperror.Invalid(errorParamMissing)
	}

	ai, e := strconv.Atoi(p.Get("amount"))
	if e != nil {
		return nil, nil, nil, apperror.InvalidCause(errorParamAmountType, e)
	}

	amount, e := appamount.New(ai, p.Get("currency"))
	if e != nil {
		return nil, nil, nil, apperror.InvalidCause(errorAmountCreation, e)
	}

	var cus appcustomer.Customer
	if p.Get("customer_reference") != "" {
		cus = appcustomer.New(p.Get("customer_reference"), "")
	}

	ps := appsource.New(p.Get("payment_source"))

	return amount, ps, cus, nil
}
