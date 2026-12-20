package c7api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

type Tag struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	ObjectType string `json:"objectType"`
}

type TagPayload_Post struct {
	ObjectId string `json:"objectId"`
	TagId    string `json:"tagId"`
}

func (tagPayload *TagPayload_Post) ToString() string {
	return fmt.Sprintf("ObjectId: %v | TagId: %v", tagPayload.ObjectId, tagPayload.TagId)
}

type TagPayload_Get struct {
	Tags  []Tag `json:"tags"`
	Total int   `json:"total"`
}

type TagPayload_Create struct {
	Title string `json:"title"`
	Type  string `json:"type"`
}

// allowed object types: "order" | "customer"
// Pass in rl or nil as required.
//
// Adding or removing a tag on an order fires the Order/Update webhook, once per change, but
// does not change the order's updatedAt. Filtering or comparing orders by updatedAt misses
// tag changes.
func AddTagById(tenant string, auth string, tagId string, targetId string, targetObjType string, retryCount int, rl genericRateLimiter) error {

	targetObjType = strings.ToLower(targetObjType)
	if targetObjType != "order" && targetObjType != "customer" {
		return errors.New("invalid object type for add tag. Must be either: order || customer")
	}

	if tagId == "" {
		return fmt.Errorf("no tagId provided")
	}

	tagPayload := TagPayload_Post{
		ObjectId: targetId,
		TagId:    tagId,
	}

	tagPayloadBytes, err := json.Marshal(tagPayload)
	if err != nil {
		return fmt.Errorf("while unmarshalling payload: %w | Tag Payload: %s", err, tagPayload.ToString())
	}

	// Does this url work with orders? Yes...
	reqUrl := strings.Replace(Endpoints.TagXObject, "{:obj}", targetObjType, 1)
	_, err = RequestWithRetryAndRead("POST", reqUrl, nil, &tagPayloadBytes, tenant, auth, retryCount, rl)
	if err != nil {
		return fmt.Errorf("while posting tag: %w | Tag Payload: %s", err, tagPayload.ToString())
	}

	return nil
}

// allowed object types: "order" | "customer"
// Pass in rl or nil as required.
//
// On an order, fires the Order/Update webhook without changing updatedAt; see AddTagById.
func RemoveTagById(tenant string, auth string, tagId string, targetId string, targetObjType string, retryCount int, rl genericRateLimiter) error {
	if targetObjType != "order" && targetObjType != "customer" {
		return errors.New("invalid object type for add tag. Must be either: order || customer")
	}

	if tagId == "" {
		return fmt.Errorf("no tagId provided")
	}

	if targetId == "" {
		return fmt.Errorf("no targetId provided")
	}

	//https://api.commerce7.com/v1/tag-x-object/customer/{tagid}/{orderid}
	//https://api.commerce7.com/v1/tag-x-object/customer/0f464186-4985-4737-bcc5-f5c33be0a591/d23cb84a-31c7-4a94-83c6-c6086fc48984
	reqUrl := strings.Replace(Endpoints.TagXObject, "{:obj}", targetObjType, 1) + "/" + tagId + "/" + targetId
	_, err := RequestWithRetryAndRead("DELETE", reqUrl, nil, nil, tenant, auth, retryCount, rl)
	if err != nil {
		return fmt.Errorf("while posting tag: %w | Tag Payload: %s", err, reqUrl)
	}

	return nil
}

// allowed object types: "order" | "customer"
//
// Pass in raw search string
func GetTags(tenant string, auth string, objectType string, query string, rl genericRateLimiter) (*TagPayload_Get, error) {
	// Lowercase and validate
	objectType = strings.ToLower(objectType)
	if objectType != "order" && objectType != "customer" {
		return nil, errors.New("invalid object type for add tag. Must be either: order || customer")
	}

	// Create url and request
	escapedQuery := url.QueryEscape(query)
	urlt := fmt.Sprintf("%s/%s?q=%s", Endpoints.Tag, objectType, escapedQuery)
	tagsResp, err := RequestWithRetryAndRead("GET", urlt, nil, nil, tenant, auth, 2, rl)
	if err != nil {
		return nil, fmt.Errorf("while getting tags: %w", err)
	}

	// unmarshall the tags
	tags := TagPayload_Get{}
	err = json.Unmarshal(*tagsResp, &tags)
	if err != nil {
		return nil, fmt.Errorf("while unmarshalling tags payload: %w", err)
	}

	return &tags, nil
}

func CreateTag(tenant, auth, objectType, tagTitle string, retryCount int, rl genericRateLimiter) (*Tag, error) {
	objectType = strings.ToLower(objectType)
	objectType = strings.ToLower(objectType)
	if objectType != "order" && objectType != "customer" {
		return nil, errors.New("invalid object type for add tag. Must be either: order || customer")
	}

	// Create payload
	tagPayload := TagPayload_Create{
		Title: tagTitle,
		Type:  "Manual",
	}

	tagPayloadJson, err := json.Marshal(tagPayload)
	if err != nil {
		return nil, fmt.Errorf("error while marshalling tag payload: %w", err)
	}

	// Get the url based on object
	reqUrl := Endpoints.Tag + "/" + objectType
	resp, err := RequestWithRetryAndRead("POST", reqUrl, nil, &tagPayloadJson, tenant, auth, retryCount, rl)
	if err != nil {
		return nil, fmt.Errorf("error from C7 while attempting to post tag payload: %w", err)
	}

	// unmarshall
	respTag := Tag{}
	err = json.Unmarshal(*resp, &respTag)
	if err != nil {
		return nil, fmt.Errorf("error from while unmarshalling C7 response: %w", err)
	}

	return &respTag, nil
}

// tagUrl returns the url for a single tag, e.g. https://api.commerce7.com/v1/tag/customer/{id}
func tagUrl(objectType, tagId string) (string, error) {
	objectType = strings.ToLower(objectType)
	if objectType != "order" && objectType != "customer" {
		return "", errors.New("invalid object type for tag. Must be either: order || customer")
	}
	if tagId == "" {
		return "", errors.New("no tagId provided")
	}
	return Endpoints.Tag + "/" + objectType + "/" + tagId, nil
}

// GetTagById returns a single tag. A missing tag returns a *C7Error with StatusCode 404.
func GetTagById(tenant, auth, objectType, tagId string, retryCount int, rl genericRateLimiter) (*Tag, error) {
	reqUrl, err := tagUrl(objectType, tagId)
	if err != nil {
		return nil, err
	}

	resp, err := RequestWithRetryAndRead("GET", reqUrl, nil, nil, tenant, auth, retryCount, rl)
	if err != nil {
		return nil, fmt.Errorf("while getting tag: %w", err)
	}

	tag := Tag{}
	if err := json.Unmarshal(*resp, &tag); err != nil {
		return nil, fmt.Errorf("while unmarshalling tag: %w", err)
	}
	return &tag, nil
}

// UpdateTag renames a manual tag. The tag keeps its id, so it stays on every object it's applied to.
func UpdateTag(tenant, auth, objectType, tagId, title string, retryCount int, rl genericRateLimiter) (*Tag, error) {
	reqUrl, err := tagUrl(objectType, tagId)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(title) == "" {
		return nil, errors.New("no title provided")
	}

	payload, err := json.Marshal(TagPayload_Create{Title: title, Type: "Manual"})
	if err != nil {
		return nil, fmt.Errorf("while marshalling tag payload: %w", err)
	}

	resp, err := RequestWithRetryAndRead("PUT", reqUrl, nil, &payload, tenant, auth, retryCount, rl)
	if err != nil {
		return nil, fmt.Errorf("while updating tag: %w", err)
	}

	tag := Tag{}
	if err := json.Unmarshal(*resp, &tag); err != nil {
		return nil, fmt.Errorf("while unmarshalling tag: %w", err)
	}
	return &tag, nil
}

// DeleteTag deletes a tag, which also removes it from every object it's applied to.
// A tag that's already gone counts as deleted.
func DeleteTag(tenant, auth, objectType, tagId string, retryCount int, rl genericRateLimiter) error {
	reqUrl, err := tagUrl(objectType, tagId)
	if err != nil {
		return err
	}

	_, err = RequestWithRetryAndRead("DELETE", reqUrl, nil, nil, tenant, auth, retryCount, rl)
	if err != nil && !IsNotFound(err) {
		return fmt.Errorf("while deleting tag: %w", err)
	}
	return nil
}

// IsNotFound reports whether err is a Commerce7 404.
func IsNotFound(err error) bool {
	var c7Err *C7Error
	return errors.As(err, &c7Err) && c7Err.StatusCode == http.StatusNotFound
}
