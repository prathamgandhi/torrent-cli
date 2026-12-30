package bencode

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

type Value interface {
	bencodedValue()
}

type Integer struct {
	Value int64
}

type List struct {
	Value []Value
}

type String struct {
	Value string
}

type Dict struct {
	Value map[string]Value
}

func (String) bencodedValue()  {}
func (Integer) bencodedValue() {}
func (List) bencodedValue()    {}
func (Dict) bencodedValue()    {}

type Unmarshaler interface {
	UnmarshalBencode(Value) (handled bool, err error)
}


func Describe(v Value) string {
	switch val := v.(type) {
	case String:
		return val.Value

	case Integer:
		return strconv.FormatInt(val.Value, 10)

	case List:
		parts := make([]string, len(val.Value))
		for i, item := range val.Value {
			parts[i] = Describe(item)
		}
		return "[" + strings.Join(parts, ", ") + "]"

	case Dict:
		parts := make([]string, 0, len(val.Value))
		for key, item := range val.Value {
			parts = append(parts, key+": "+Describe(item))
		}
		return "{" + strings.Join(parts, ", ") + "}"
	}
	return ""
}

func (d Dict) String(key string) (*string, error) {
	v, exists := d.Value[key]
	if !exists {
		return nil, fmt.Errorf("Failed to access key: %s in dictionary %#v", key, d)
	}
	pString, ok := v.(String)
	if !ok {
		return nil, fmt.Errorf("The accessed value %#v is not a string", v)
	}
	return &pString.Value, nil
}

func (d Dict) Integer(key string) (*int64, error) {
	v, exists := d.Value[key]
	if !exists {
		return nil, fmt.Errorf("Failed to access key: %s in dictionary %#v", key, d)
	}
	pInt, ok := v.(Integer)
	if !ok {
		return nil, fmt.Errorf("The accessed value %#v is not int64", v)
	}
	return &pInt.Value, nil
}

func (d Dict) List(key string) (*List, error) {
	v, exists := d.Value[key]
	if !exists {
		return nil, fmt.Errorf("Failed to access key: %s in dictionary %#v", key, d)
	}
	pList, ok := v.(List)
	if !ok {
		return nil, fmt.Errorf("The accessed value %#v is not a List", v)
	}
	return &pList, nil
}

func (d Dict) Dict(key string) (*Dict, error) {
	v, exists := d.Value[key]
	if !exists {
		return nil, fmt.Errorf("Failed to access key: %s in dictionary %#v", key, d)
	}
	pDict, ok := v.(Dict)
	if !ok {
		return nil, fmt.Errorf("The accessed value %#v is not a Dict", v)
	}
	return &pDict, nil
}

func walkStructs(v reflect.Value, bencodedData Value, fieldName string) error {
	t := v.Type()
	if !v.CanSet() {
		return fmt.Errorf("Field %s is unsettable", t.Name())
	}

	if v.CanAddr() {
		if u, ok := v.Addr().Interface().(Unmarshaler); ok {
			handled, err := u.UnmarshalBencode(bencodedData)
			if err != nil {
				return fmt.Errorf("field %s: %w", fieldName, err)
			}
			if handled {
				return nil
			}
		}
	}

	switch t.Kind() {
	case reflect.String:
		bString, ok := bencodedData.(String)
		if !ok {
			return fmt.Errorf("Error while parsing %#v as String for field %s", bencodedData, fieldName)
		}
		v.SetString(bString.Value)
	case reflect.Int64:
		bInt, ok := bencodedData.(Integer)
		if !ok {
			return fmt.Errorf("Error while parsing %#v as Integer for field %s", bencodedData, fieldName)
		}
		v.SetInt(bInt.Value)
	case reflect.Pointer:
		ptr := reflect.New(t.Elem())
		if err := walkStructs(ptr.Elem(), bencodedData, fieldName); err != nil {
			return err
		}
		v.Set(ptr)
	case reflect.Slice:
		bList, ok := bencodedData.(List)
		if !ok {
			return fmt.Errorf("Error while parsing %#v as List for field %s", bencodedData, fieldName)
		}
		bencodedSlice := bList.Value
		normalizedSlice := reflect.MakeSlice(v.Type(), len(bencodedSlice), len(bencodedSlice))
		for i, val := range bencodedSlice {
			if err := walkStructs(normalizedSlice.Index(i), val, fmt.Sprintf("%s[%d]", fieldName, i)); err != nil {
				return err
			}
		}
		v.Set(normalizedSlice)
	case reflect.Struct:
		bDict, ok := bencodedData.(Dict)
		if !ok {
			return fmt.Errorf("Error while parsing %#v as Dict", bencodedData)
		}
		for i := 0; i < t.NumField(); i++ {
			t_field := t.Field(i)
			v_field := v.Field(i)

			bencodedTag := t_field.Tag.Get("bencode")
			if bencodedTag == "" {
				continue	
			}
			if !v_field.CanSet() {
				return fmt.Errorf("Field %s is unsettable", t_field.Name)
			}
			val, exists := bDict.Value[bencodedTag]
			if !exists {
				continue
			}
			err := walkStructs(v_field, val, t_field.Name)
			if err != nil {
				return err
			}	
		}
	default:
		return fmt.Errorf("Cannot assign a bencoded value to type: %s. The type has to be one of string, int64, slice or struct", t.Kind())
	}
	return nil
}

func Unmarshal(bencodedData Value, dst any) error {
	dst_value := reflect.ValueOf(dst)

	if dst_value.Kind() != reflect.Ptr || dst_value.IsNil() || dst_value.Elem().Kind() != reflect.Struct {
		return errors.New("Input should be a non-nil pointer to a struct")
	}

	bencodedDict, ok := bencodedData.(Dict)
	if !ok {
		return errors.New("The bencoded data has to be a dictionary")
	}

	return walkStructs(dst_value.Elem(), bencodedDict, "root")
}
