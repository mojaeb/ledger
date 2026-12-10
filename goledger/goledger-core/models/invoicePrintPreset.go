package models

// InvoicePrintPreset stores layout choices separately from invoice data.
type InvoicePrintPreset struct {
	ID              uint64 `json:"id,omitempty"`
	Name            string `json:"name"`
	Paper           string `json:"paper"`
	Footer          string `json:"footer"`
	Title           string `json:"title"`
	HideBusiness    bool   `json:"hide_business"`
	HideDescription bool   `json:"hide_description"`
	HideUnitPrice   bool   `json:"hide_unit_price"`
}
