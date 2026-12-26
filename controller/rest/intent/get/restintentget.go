package apprestintentget

import (
	"encoding/json"
	"fmt"
	"net/http"

	appcurrency "github.com/lelledev/upaygo/currency"
	apperror "github.com/lelledev/upaygo/error"
	apppaymentintentget "github.com/lelledev/upaygo/payment/intent/get"

	"github.com/gorilla/mux"
)

const (
	URL    = "/payment_intents/{id}"
	Method = http.MethodGet

	responseTye = "application/json"

	errorParamQueryMissing = "error during the query parsing: missing currency"
	errorCurrencyParsing   = "error during the currency parsing"
	errorIntentEncoding    = "error during the intent encoding: %w"
)

// @Summary Get an intent
// @Description Get an existing intent
// @Tags Intent
// @Produce json
// @Param id path string true "Stripe PaymentIntent ID (pi_...)"
// @Param currency query string true "ISO 4217 currency code, which selects the Stripe keys"
// @Success 200 {object} apppaymentintent.i
// @Failure 400 {object} apperror.RESTError "Missing or invalid parameter, or a request that Stripe rejects"
// @Failure 404 {object} apperror.RESTError "Intent not found"
// @Failure 500 {object} apperror.RESTError "Service error, such as an invalid Stripe key"
// @Failure 502 {object} apperror.RESTError "Stripe error"
// @Failure default {object} apperror.RESTError "Any other 4xx status from Stripe"
// @Router /payment_intents/{id} [get]
func Handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", responseTye)

	ID, cur, e := getParams(r)
	if e != nil {
		apperror.WriteJSON(w, e)
		return
	}

	appintent, e := apppaymentintentget.Get(ID, cur)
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

	cursym := r.URL.Query().Get("currency")
	if cursym == "" {
		return "", nil, apperror.Invalid(errorParamQueryMissing)
	}

	cur, e := appcurrency.New(cursym)
	if e != nil {
		return "", nil, apperror.InvalidCause(errorCurrencyParsing, e)
	}

	return ID, cur, nil
}
