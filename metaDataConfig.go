package c7api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

// Commerce7 metadata-config data types. Commerce7 accepts a fixed set of dataType strings.
// There is no currency type: a Number shows as a plain number (9382.54). To show money as
// currency, use String and send the formatted text ("$9,382.54").
const (
	MetaDataTypeNumber    = "Number"
	MetaDataTypeString    = "String"
	MetaDataTypeDate      = "Date Picker"
	MetaDataTypeYesNo     = "Yes / No"
	MetaDataTypeTrueFalse = "True / False"
	MetaDataTypeRadio     = "Radio"
	MetaDataTypeCheckbox  = "Checkbox"
	MetaDataTypeSelect    = "Select"
	MetaDataTypeHTML      = "HTML"
	MetaDataTypeInteger   = "Integer"
	MetaDataTypeTextArea  = "TextArea"
)

type MetaDataConfig struct {
	Id         string   `json:"id"`
	Title      string   `json:"title"`
	ObjectType string   `json:"objectType"`
	Code       string   `json:"code"`
	DataType   string   `json:"dataType"`
	IsRequired bool     `json:"isRequired"`
	Options    []string `json:"options"`
	SortOrder  int      `json:"sortOrder"`
	CreatedAt  string   `json:"createdAt"`
	UpdatedAt  string   `json:"updatedAt"`
}

type MetaDataConfigPayload struct {
	MetaDataConfigs []MetaDataConfig `json:"metaDataConfigs"`
	Total           int              `json:"total"`
}

// New meta data / custom field
type MetaDataConfigPost struct {
	Title      string   `json:"title"`
	Code       string   `json:"code"`
	DataType   string   `json:"dataType"`
	IsRequired bool     `json:"isRequired"`
	SortOrder  int      `json:"sortOrder"`
	Options    []string `json:"options"`
}

// For updating existing metadata config
type MetaDataConfigPut struct {
	Title      string   `json:"title"`
	DataType   string   `json:"dataType"`
	IsRequired bool     `json:"isRequired"`
	SortOrder  int      `json:"sortOrder"`
	Options    []string `json:"options"`
}

func GetMetaDataConfigs(tenant, obj, q, c7appAuthEncoded string, retryCount int, rl genericRateLimiter) (*MetaDataConfigPayload, error) {
	reqUrl := Endpoints.MetaDataConfig + url.PathEscape(obj)
	resp, err := RequestWithRetryAndRead(http.MethodGet, reqUrl, nil, nil, tenant, c7appAuthEncoded, retryCount, rl)
	if err != nil {
		return nil, err
	}

	var metaDataConfigPayload MetaDataConfigPayload
	err = json.Unmarshal(*resp, &metaDataConfigPayload)
	if err != nil {
		return nil, err
	}
	return &metaDataConfigPayload, nil
}

func GetMetaDataConfigById(metadataId, objectType, tenant, c7AppAuthEncoded string, retryCount int, rl genericRateLimiter) (*MetaDataConfig, error) {

	if !IsValidMetaDataConfigObjectType(objectType) {
		return nil, fmt.Errorf("not a valid object type for the metadata endpoint")
	}

	reqUrl := Endpoints.MetaDataConfig + objectType + "/" + metadataId

	resp, err := RequestWithRetryAndRead(http.MethodGet, reqUrl, nil, nil, tenant, c7AppAuthEncoded, retryCount, rl)
	if err != nil {
		return nil, fmt.Errorf("failed to get metadata: %w", err)
	}

	var c7MetaData MetaDataConfig
	if err := json.Unmarshal(*resp, &c7MetaData); err != nil {
		return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
	}

	return &c7MetaData, nil
}

// Request
//
// {"title":"d2","code":"d2","dataType":"Select","isRequired":false,"sortOrder":1,"options":["21e2","2323"]}
//
// # Response on success
//
// {"id":"05c64236-d697-42dc-a3d7-bdb96774e4a2","title":"d2","objectType":"Customer","code":"d2","dataType":"Select","isRequired":false,"options":["21e2","2323"],"sortOrder":1,"createdAt":"2026-06-10T04:37:01.830Z","updatedAt":"2026-06-10T04:37:01.830Z"}
func PostMetaDataConfig(objectPayload *MetaDataConfigPost, objectType, tenant, c7AppAuthEncoded string, retryCount int, rl genericRateLimiter) (*MetaDataConfig, error) {

	if !IsValidMetaDataConfigObjectType(objectType) {
		return nil, fmt.Errorf("not a valid object type for the metadata endpoint: %s", objectType)
	}

	objectBytes, err := json.Marshal(objectPayload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal metadata object payload: %w", err)
	}

	reqUrl := Endpoints.MetaDataConfig + objectType

	resp, err := RequestWithRetryAndRead(http.MethodPost, reqUrl, nil, &objectBytes, tenant, c7AppAuthEncoded, retryCount, rl)
	if err != nil {
		return nil, fmt.Errorf("failed to get metadata: %w", err)
	}

	var c7MetaData MetaDataConfig
	if err := json.Unmarshal(*resp, &c7MetaData); err != nil {
		return nil, fmt.Errorf("failed to unmarshal metadata after attempted post: %w", err)
	}

	return &c7MetaData, nil
}

func DeleteMetaDataConfigById(objectId, objectType, tenant, c7AppAuthEncoded string, retryCount int, rl genericRateLimiter) error {

	if !IsValidMetaDataConfigObjectType(objectType) {
		return fmt.Errorf("not a valid object type for the metadata endpoint")
	}

	reqUrl := Endpoints.MetaDataConfig + objectType + "/" + objectId

	_, err := RequestWithRetryAndRead(http.MethodPut, reqUrl, nil, nil, tenant, c7AppAuthEncoded, retryCount, rl)
	if err != nil {
		return fmt.Errorf("failed to get metadata: %w", err)
	}

	return nil
}

// PutMetaDataConfig updates a custom field's config. It can change the dataType of a field that
// already holds values, for example Number to String. Commerce7 checks values against the field's
// current type, so values in the new type are rejected (422, "must be a number") until the change is made.
func PutMetaDataConfig(objectPayload *MetaDataConfigPut, objectType, objectId, tenant, c7AppAuthEncoded string, retryCount int, rl genericRateLimiter) (*MetaDataConfig, error) {

	if !IsValidMetaDataConfigObjectType(objectType) {
		return nil, fmt.Errorf("not a valid object type for the metadata endpoint: %s", objectType)
	}

	objectBytes, err := json.Marshal(objectPayload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal metadata object payload: %w", err)
	}

	reqUrl := Endpoints.MetaDataConfig + objectType + "/" + objectId

	resp, err := RequestWithRetryAndRead(http.MethodPut, reqUrl, nil, &objectBytes, tenant, c7AppAuthEncoded, retryCount, rl)
	if err != nil {
		return nil, fmt.Errorf("failed to get metadata: %w", err)
	}

	var c7MetaData MetaDataConfig
	if err := json.Unmarshal(*resp, &c7MetaData); err != nil {
		return nil, fmt.Errorf("failed to unmarshal metadata after attempted post: %w", err)
	}

	return &c7MetaData, nil
}
