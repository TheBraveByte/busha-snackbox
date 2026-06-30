package busha

import (
	"context"
	"net/http"
	"net/url"
)

type CustomersClient struct{ c *Client }

type Address struct {
	AddressLine1 string `json:"address_line_1"`
	AddressLine2 string `json:"address_line_2,omitempty"`
	City         string `json:"city,omitempty"`
	State        string `json:"state,omitempty"`
	PostalCode   string `json:"postal_code,omitempty"`
	CountryID    string `json:"country_id"`
}

type IdentifyingInformation struct {
	Type       IdentificationType `json:"type"`
	Number     string             `json:"number,omitempty"`
	Country    string             `json:"country"`
	ImageFront string             `json:"image_front"`
	ImageBack  string             `json:"image_back,omitempty"`
}

type BusinessDocument struct {
	Purposes []string `json:"purposes"`
	File     string   `json:"file"`
}

type BusinessOwner struct {
	FirstName           string   `json:"first_name"`
	LastName            string   `json:"last_name"`
	Role                []string `json:"role"`
	PercentageOwnership int      `json:"percentage_ownership"`
	IsPEP               bool     `json:"is_pep"`
	Nationality         string   `json:"nationality"`
	BVN                 string   `json:"bvn,omitempty"`
}

type BusinessRegistration struct {
	BusinessType             string `json:"business_type,omitempty"`
	BusinessStructure        string `json:"business_structure,omitempty"`
	BusinessRegulationStatus string `json:"business_regulation_status,omitempty"`
	RegistrationNumber       string `json:"registration_number,omitempty"`
	TaxIdentificationNumber  string `json:"tax_identification_number,omitempty"`
	CorporateGroupStatus     string `json:"corporate_group_status,omitempty"`
	ExchangeListingStatus    string `json:"exchange_listing_status,omitempty"`
	LicenseNumber            string `json:"license_number,omitempty"`
}

type BusinessTransaction struct {
	Purpose                 string `json:"purpose,omitempty"`
	MonthlyTransactionValue string `json:"monthly_transaction_value,omitempty"`
	MonthlyTransactionCount string `json:"monthly_transaction_count,omitempty"`
	ClientTransactionStatus string `json:"client_transaction_status,omitempty"`
	APIAccessNeeded         bool   `json:"api_access_needed,omitempty"`
	APIIntegrationURL       string `json:"api_integration_url,omitempty"`
}

type CustomerInput struct {
	Email                     string                   `json:"email,omitempty"`
	HasAcceptedTerms          bool                     `json:"has_accepted_terms,omitempty"`
	Type                      CustomerType             `json:"type,omitempty"`
	CountryID                 string                   `json:"country_id,omitempty"`
	Phone                     string                   `json:"phone,omitempty"`
	Address                   *Address                 `json:"address,omitempty"`
	BirthDate                 string                   `json:"birth_date,omitempty"`
	FirstName                 string                   `json:"first_name,omitempty"`
	LastName                  string                   `json:"last_name,omitempty"`
	IdentifyingInformation    []IdentifyingInformation `json:"identifying_information,omitempty"`
	BusinessName              string                   `json:"business_name,omitempty"`
	BusinessIndustry          string                   `json:"business_industry,omitempty"`
	BusinessIncorporationDate string                   `json:"business_incorporation_date,omitempty"`
	BusinessRegistration      *BusinessRegistration    `json:"business_registration,omitempty"`
	BusinessTransaction       *BusinessTransaction     `json:"business_transaction,omitempty"`
	BusinessOwners            []BusinessOwner          `json:"business_owners,omitempty"`
	Documents                 []BusinessDocument       `json:"documents,omitempty"`
}

type Customer struct {
	ID           string         `json:"id"`
	Type         CustomerType   `json:"type"`
	Email        string         `json:"email"`
	Status       CustomerStatus `json:"status"`
	FirstName    string         `json:"first_name,omitempty"`
	LastName     string         `json:"last_name,omitempty"`
	BusinessName string         `json:"business_name,omitempty"`
	CreatedAt    string         `json:"created_at,omitempty"`
}

type Industry struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type TokenShareInput struct {
	Token string `json:"token"`
}

func (s *CustomersClient) Create(ctx context.Context, in CustomerInput, opts ...RequestOption) (*Customer, error) {
	return do[Customer](ctx, s.c, http.MethodPost, "/v1/customers", in, nil, opts...)
}
func (s *CustomersClient) Get(ctx context.Context, id string, opts ...RequestOption) (*Customer, error) {
	return do[Customer](ctx, s.c, http.MethodGet, "/v1/customers/"+id, nil, nil, opts...)
}
func (s *CustomersClient) List(ctx context.Context, lo ListOptions, opts ...RequestOption) (*[]Customer, error) {
	return do[[]Customer](ctx, s.c, http.MethodGet, "/v1/customers", nil, lo.apply(nil), opts...)
}
func (s *CustomersClient) Update(ctx context.Context, id string, in CustomerInput, opts ...RequestOption) (*Customer, error) {
	return do[Customer](ctx, s.c, http.MethodPut, "/v1/customers/"+id, in, nil, opts...)
}
func (s *CustomersClient) Delete(ctx context.Context, id string, opts ...RequestOption) error {
	_, err := do[struct{}](ctx, s.c, http.MethodDelete, "/v1/customers/"+id, nil, nil, opts...)
	return err
}

func (s *CustomersClient) Verify(ctx context.Context, id string, opts ...RequestOption) (*Customer, error) {
	return do[Customer](ctx, s.c, http.MethodPost, "/v1/customers/"+id+"/verify", struct{}{}, nil, opts...)
}

func (s *CustomersClient) ListIndustries(ctx context.Context, opts ...RequestOption) (*[]Industry, error) {
	return do[[]Industry](ctx, s.c, http.MethodGet, "/v1/customers/industries", nil, nil, opts...)
}

func (s *CustomersClient) Export(ctx context.Context, lo ListOptions, opts ...RequestOption) (*map[string]any, error) {
	return do[map[string]any](ctx, s.c, http.MethodGet, "/v1/customers/export", nil, lo.apply(nil), opts...)
}

func (s *CustomersClient) ShareToken(ctx context.Context, id string, in TokenShareInput, opts ...RequestOption) error {
	_, err := do[struct{}](ctx, s.c, http.MethodPost, "/v1/customers/"+id+"/token-share", in, nil, opts...)
	return err
}

var _ = url.Values{}
