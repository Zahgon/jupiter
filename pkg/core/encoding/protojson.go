package encoding

import (
	v4 "github.com/labstack/echo/v4"
)

type ProtoJsonSerializer struct {
	v4.JSONSerializer
}

func (s *ProtoJsonSerializer) Serialize(c v4.Context, i interface{}, indent string) error {
	_ = "STUB: not implemented"
	return nil
}

func (s *ProtoJsonSerializer) Deserialize(c v4.Context, i interface{}) error {
	_ = "STUB: not implemented"
	return nil
}
