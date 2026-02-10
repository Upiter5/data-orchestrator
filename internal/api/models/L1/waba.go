package models

// WabaApiKey represents a WhatsApp Business API key structure.
// It contains the API key required for authenticating with WhatsApp Business API.
type WabaApiKey struct {
	WabaApiKey string `json:"waba_api_key"`
}

// WhatsappBusinessAccountId represents a structure containing both WhatsApp Business API key
// and WhatsApp Business Account ID. This is commonly used for operations that require
// both authentication and account identification.
type WhatsappBusinessAccountId struct {
	WabaApiKey                string `json:"waba_api_key"`
	WhatsappBusinessAccountID string `json:"whatsapp_business_account_id"`
}

// WabaTemplateMessage represents a WhatsApp Business API template message structure.
// It contains all necessary fields to send a pre-approved template message through WhatsApp Business API.
type WabaTemplateMessage struct {
	WabaApiKey    string `json:"waba_api_key"`
	PhoneNumberID string `json:"phone_number_id"`
	To            string `json:"to"`
	TemplateName  string `json:"template_name"`
}

// WabaTextMessage represents a WhatsApp Business API text message structure.
// It contains all necessary fields to send a simple text message through WhatsApp Business API.
type WabaTextMessage struct {
	WabaApiKey    string `json:"waba_api_key"`
	PhoneNumberID string `json:"phone_number_id"`
	To            string `json:"to"`
	Body          string `json:"body"`
}

// OrchestratorWebhookMetadata represents metadata for webhook events processed by the orchestrator.
// It contains information about the contact and phone number associated with the webhook event.
type OrchestratorWebhookMetadata struct {
	Name          string `json:"name"`
	Phone         string `json:"phone"`
	PhoneNumberID string `json:"phone_number_id"`
	CertReged     bool   `json:"cert_reged"`
}

// WebhookMetadata represents configuration metadata for WhatsApp Business API webhooks.
// It contains all necessary information to set up and manage webhook endpoints for receiving WhatsApp events.
type WebhookMetadata struct {
	WabaApiKey                string `json:"waba_api_key"`
	WhatsappBusinessAccountID string `json:"whatsapp_business_account_id"`
	WebhookWay                string `json:"webhook_way"`
	CallbackURL               string `json:"callback_url"`
	MarkerConfirm             string `json:"marker_confirm"`
}

// CertRegister represents a certificate registration request for WhatsApp Business API.
// It contains the necessary information to register a certificate for a phone number.
type CertRegister struct {
	WabaApiKey                string `json:"waba_api_key"`
	PhoneNumberID             string `json:"phone_number_id"`
	WhatsappBusinessAccountID string `json:"whatsapp_business_account_id"`
	Cert                      string `json:"cert"`
	Pin                       string `json:"pin"`
}

// WebhookRegistrationSuccess represents a notification sent to the orchestrator
// when a webhook is successfully registered in Meta's WhatsApp Business API.
type WebhookRegistrationSuccess struct {
	WhatsappBusinessAccountID string `json:"whatsapp_business_account_id"`
}

// WebhookInitRequest represents query parameters for webhook verification.
// It contains the parameters sent by Meta during the webhook verification process.
type WebhookInitRequest struct {
	WebhookWay     string `uri:"webhook_way" json:"-"`
	HubMode        string `form:"hub_mode" json:"-"`
	HubChallenge   string `form:"hub_challenge" json:"-"`
	HubVerifyToken string `form:"hub_verify_token" json:"-"`
}

// WebhookPostRequest represents a POST request to a webhook endpoint.
// It contains the webhook way identifier for routing webhook events.
type WebhookPostRequest struct {
	WebhookWay string `uri:"webhook_way" json:"-"`
}

// CheckWabaApiKeyRequest represents a request to validate a WhatsApp Business API key.
// It contains the API key to be verified for validity and access permissions.
type CheckWabaApiKeyRequest struct {
	WabaApiKey string `json:"waba_api_key"`
}

// CheckWhatsappBusinessAccountIdRequest represents a request to validate a WhatsApp Business Account ID.
// It contains both the API key and account ID to be verified for validity and access permissions.
type CheckWhatsappBusinessAccountIdRequest struct {
	WabaApiKey                string `json:"waba_api_key"`
	WhatsappBusinessAccountID string `json:"whatsapp_business_account_id"`
}

// GetAllPhonesRequest represents a request to retrieve all phone numbers
// associated with a WhatsApp Business Account.
type GetAllPhonesRequest struct {
	WabaApiKey                string `json:"waba_api_key"`
	WhatsappBusinessAccountID string `json:"whatsapp_business_account_id"`
}

// IncomingMessage represents an incoming WhatsApp message received through webhook.
// It contains all the metadata and content of the received message.
type IncomingMessage struct {
	WebhookLogin  string `json:"webhook_login"`
	MessageFrom   string `json:"message_from"`
	MessageID     string `json:"message_id"`
	PhoneNumberID string `json:"phone_number_id"`
	Time          string `json:"time"`
	Body          string `json:"body"`
}

// GetContactsRequest represents a request to retrieve contacts for a specific phone number.
// It contains the phone number ID and API key required for the request.
type GetContactsRequest struct {
	PhoneNumberID string `json:"phone_number_id"`
	WabaApiKey    string `json:"waba_api_key"`
}

// GetContactsResponse represents the response containing a list of contacts.
// It wraps an array of WabaContactResponse objects.
type GetContactsResponse struct {
	Contacts []WabaContactResponse `json:"contacts"`
}

// WabaContactResponse represents a single contact in the WhatsApp Business API response.
// It contains the phone number of the contact.
type WabaContactResponse struct {
	Phone string `json:"phone"`
}

// GetDialogsRequest represents a request to retrieve all dialogs for a specific phone number.
// It contains the phone number ID and API key required for the request.
type GetDialogsRequest struct {
	WabaApiKey    string `json:"waba_api_key"`
	PhoneNumberID string `json:"phone_number_id"`
}

// GetDialogRequest represents a request to retrieve a specific dialog between two phone numbers.
// It contains the phone number ID, API key, and the other phone number for the dialog.
type GetDialogRequest struct {
	WabaApiKey    string `json:"waba_api_key"`
	PhoneNumberID string `json:"phone_number_id"`
	OtherPhone    string `json:"other_phone"`
}

// GetDialogsResponse represents the response containing a list of dialogs.
// It wraps an array of WabaDialogResponse objects.
type GetDialogsResponse struct {
	Dialogs []WabaDialogResponse `json:"dialogs"`
}

// WabaDialogResponse represents a single dialog in the WhatsApp Business API response.
// It contains the phone number and an array of messages in the dialog.
type WabaDialogResponse struct {
	Phone  string              `json:"phone"`
	Dialog []WabaDialogMessage `json:"dialogs"`
}

// WabaDialogMessage represents a single message within a dialog.
// It contains the message direction, body content, and timestamp.
type WabaDialogMessage struct {
	Direction string `json:"direction"`
	Body      string `json:"body"`
	Time      string `json:"time"`
}

// GetAllTemplatesRequest represents a request to retrieve all message templates
// for a WhatsApp Business Account.
type GetAllTemplatesRequest struct {
	WabaApiKey                string `json:"waba_api_key"`
	WhatsappBusinessAccountID string `json:"whatsapp_business_account_id"`
}
