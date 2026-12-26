package apprestintentcapture

import (
	"encoding/json"
	"fmt"
	"net/http"

	appcurrency "github.com/lelledev/upaygo/currency"
	apperror "github.com/lelledev/upaygo/error"
	apppaymentintentcapture "github.com/lelledev/upaygo/payment/intent/capture"

	"github.com/gorilla/mux"
)

const (
	URL    = "/payment_intents/{id}/capture"
	Method = http.MethodPost

	responseTye = "application/json"

	errorParsingParam        = "error during the payload parsing"
	errorParamPayloadMissing = "missing payload mandatory parameters to capture a payment intent"
	errorCurrencyParsing     = "error during the currency parsing"
	errorIntentEncoding      = "error during the intent encoding: %w"
)

// @Summary Capture an intent
// @Description Capture an authorized intent, whose status is requires_capture
// @Tags Intent
// @Accept x-www-form-urlencoded
// @Produce json
// @Param id path string true "Stripe PaymentIntent ID (pi_...)"
// @Param currency formData string true "ISO 4217 currency code, which selects the Stripe keys"
// @Success 200 {object} apppaymentintent.i
// @Failure 400 {object} apperror.RESTError "Missing or invalid parameter, or a request that Stripe rejects"
// @Failure 402 {object} apperror.RESTError "Card declined"
// @Failure 404 {object} apperror.RESTError "Intent not found"
// @Failure 500 {object} apperror.RESTError "Service error, such as an invalid Stripe key"
// @Failure 502 {object} apperror.RESTError "Stripe error"
// @Failure default {object} apperror.RESTError "Any other 4xx status from Stripe"
// @Router /payment_intents/{id}/capture [post]
func Handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", responseTye)

	ID, cur, e := getParams(r)
	if e != nil {
		apperror.WriteJSON(w, e)
		return
	}

	appintent, e := apppaymentintentcapture.Capture(ID, cur)
	if e != nil {
		apperror.WriteJSON(w, e)
		return
	}

	if e = json.NewEncoder(w).Encode(appintent); e != nil {
		apperror.WriteJSON(w, fmt.Errorf(errorIntentEncoding, e))
	}
}

// Get and transform the payload params into domain structs
func getParams(r *http.Request) (string, appcurrency.Currency, error) {
	vars := mux.Vars(r)
	ID := vars["id"]

	if e := r.ParseForm(); e != nil {
		return "", nil, apperror.InvalidCause(errorParsingParam, e)
	}

	p := r.Form
	if p.Get("currency") == "" {
		return "", nil, apperror.Invalid(errorParamPayloadMissing)
	}

	cur, e := appcurrency.New(p.Get("currency"))
	if e != nil {
		return "", nil, apperror.InvalidCause(errorCurrencyParsing, e)
	}

	return ID, cur, nil
}
