// Code generated from JSON Schema using quicktype. DO NOT EDIT.
// To parse and unparse this JSON data, add this code to your project and do:
//
//    validateBody, err := UnmarshalValidateBody(bytes)
//    bytes, err = validateBody.Marshal()
//
//    receiveMessage, err := UnmarshalReceiveMessage(bytes)
//    bytes, err = receiveMessage.Marshal()

package models

import "encoding/json"

func UnmarshalValidateBody(data []byte) (ValidateBody, error) {
	var r ValidateBody
	err := json.Unmarshal(data, &r)
	return r, err
}

func (r *ValidateBody) Marshal() ([]byte, error) {
	return json.Marshal(r)
}

func UnmarshalReceiveMessage(data []byte) (ReceiveMessage, error) {
	var r ReceiveMessage
	err := json.Unmarshal(data, &r)
	return r, err
}

func (r *ReceiveMessage) Marshal() ([]byte, error) {
	return json.Marshal(r)
}

type ValidateBody struct {
	Context    map[string]interface{} `json:"context,omitempty"`
	Identifier *string                `json:"identifier,omitempty"`
}

type ReceiveMessage struct {
	CompanyID  *float64               `json:"companyId,omitempty"`
	Context    map[string]interface{} `json:"context,omitempty"`
	Identifier string                 `json:"identifier"`
	Slug       string                 `json:"slug"`
}
