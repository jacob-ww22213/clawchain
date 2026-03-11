package types

import (
	"encoding/json"
	"fmt"

	collcodec "cosmossdk.io/collections/codec"
)

type JSONValueCodec[T any] struct{}

func NewJSONValueCodec[T any]() collcodec.ValueCodec[T] {
	return JSONValueCodec[T]{}
}

func (JSONValueCodec[T]) Encode(value T) ([]byte, error) {
	return json.Marshal(value)
}

func (JSONValueCodec[T]) Decode(b []byte) (T, error) {
	var value T
	err := json.Unmarshal(b, &value)
	return value, err
}

func (JSONValueCodec[T]) EncodeJSON(value T) ([]byte, error) {
	return json.Marshal(value)
}

func (JSONValueCodec[T]) DecodeJSON(b []byte) (T, error) {
	var value T
	err := json.Unmarshal(b, &value)
	return value, err
}

func (JSONValueCodec[T]) Stringify(value T) string {
	raw, err := json.Marshal(value)
	if err != nil {
		return ""
	}
	return string(raw)
}

func (JSONValueCodec[T]) ValueType() string {
	var zero T
	return fmt.Sprintf("%T", zero)
}
