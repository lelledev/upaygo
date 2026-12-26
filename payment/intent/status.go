package apppaymentintent

const (
	requiresconfirmation = "requires_confirmation"
	requirescapture      = "requires_capture"
	canceled             = "canceled"
	succeeded            = "succeeded"
)

type status struct {
	S string `json:"gateway_reference"` // Stripe PaymentIntent status, such as requires_capture
} // @name Status
