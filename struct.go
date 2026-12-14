package binder

import (
	"errors"
	"fmt"
	"reflect"
	"slices"

	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	errors2 "github.com/alumigo/errors"
	"github.com/alumigo/schema"
	"github.com/samber/lo"
)

type Struct struct {
	schema.StructSchema

	conversions conversion.ConversionsAny
	ComposeValidatorAny
	fields       []Field
	publicFields []Field
}

func NewStruct(n schema.Schema) (Bind, bool, error) {

	structNode, ok := n.(schema.StructSchema)
	if !ok {
		return nil, false, nil
	}

	result := &Struct{
		StructSchema: structNode,
	}

	for _, nodeF := range structNode.Fields(true) {

		bindField, ok2, err := NewStructField(nodeF)
		if err != nil {
			return nil, false, err
		}
		if !ok2 || bindField == nil {
			return nil, false, errors.New("unable to resolve nodeField")
		}

		result.fields = append(result.fields, bindField)

	}

	result.fields = slices.Clip(result.fields)
	result.publicFields = lo.Map(result.fields, func(item Field, index int) Field {

		if item.Field().IsExported() {
			return item
		}

		return nil
	})

	return result, true, nil
}

func (this *Struct) Traverse(fn schema.Traverser) error {

	err := fn(this)
	if err != nil {
		return err
	}

	return this.TraverseFields(fn)

}

func (this *Struct) TraverseFields(fn schema.Traverser) (err error) {

	for _, field := range this.fields {

		if field == nil {
			continue
		}

		err = field.Traverse(fn)
		if err != nil {
			return err
		}
	}

	return err

}

func (this *Struct) ConcreteNode() schema.Schema {

	return this
}

func (this *Struct) FieldIndexes() (result []int) {

	for i, field := range this.publicFields {

		if field != nil {
			result = append(result, i)
		}
	}

	return
}

func (this *Struct) Fields(onlyExported bool) []schema.Field {

	return lo.Map(this.FieldsBinder(onlyExported), func(item Field, index int) schema.Field {
		return item
	})
}

func (this *Struct) FieldsBinder(onlyExported bool) []Field {

	fields := this.publicFields

	if onlyExported {
		fields = lo.Filter(fields, func(item Field, index int) bool {
			return item.Field().IsExported()
		})
	}

	return fields
}

func (this *Struct) Field(index int) schema.Field {

	return this.FieldBinder(index)
}

func (this *Struct) FieldBinder(index int) Field {

	return this.fields[index]
}

func (this *Struct) AddConversions(conversions ...conversion.ConversionAny) {

	this.conversions.AddAny(conversions...)
	this.conversions = slices.Clip(conversion.FilterResultFromValue(this.conversions, this.Create(), nil))
}

func (this *Struct) IsSettable(value any) bool {

	return PointerTo(this.Type(), value)

}

func (this *Struct) setIterator(target reflect.Value, sourceKeyValue container.MapGetAny) (bool, error) {

	var ok bool
	var oks bool
	errs := errors2.Map{}

	for _, pf := range this.publicFields {

		keys := pf.Names()

		if len(keys) == 0 {
			continue
		}

		var result container.GetAny

		var tag string
		var err error

		for _, tag = range keys {
			var item any
			item, ok, err = sourceKeyValue.GetItemAny(tag)
			if err != nil {
				errs[tag] = err
				break
			}
			if ok {
				result, ok = item.(container.GetAny)
				if !ok {
					result = container.NewValue(item)
				}
				break
			}
		}

		if result != nil {

			ok, err = pf.SetReflect(target, result)
			if err != nil {
				errs[tag] = err
				continue
			}
		}

		oks = oks || ok
	}

	if len(errs) > 0 {
		return false, errs
	}

	return oks, nil
}

func (this *Struct) setDirect(rv reflect.Value, value container.GetAny) (ok bool, err error) {

	val := value.GetAny()

	if len(this.conversions) > 0 {

		var converted any
		converted, ok, err = this.conversions.ConvertAny(value.GetAny())
		if err != nil {
			return false, err
		}
		if ok {
			val = converted
		}

	}

	if this.Type() == reflect.TypeOf(val) {

		rv.Elem().Set(reflect.ValueOf(val))
		return true, nil
	}

	return false, nil
}

func (this *Struct) Set(target any, value container.GetAny) (bool, error) {

	return this.SetReflect(reflect.ValueOf(target), value)

}

func (this *Struct) Validate(target any) error {

	return this.ValidateReflectValue(reflect.ValueOf(target))

}

func (this *Struct) SetReflect(rv reflect.Value, value container.GetAny) (ok bool, err error) {

	sourceKeyValue, isKeyValue := value.(container.MapGetAny)
	if isKeyValue {
		ok, err = this.setIterator(rv, sourceKeyValue)
		if ok || err != nil {
			return ok, err
		}
	}

	ok, err = this.setDirect(rv, value)
	if ok || err != nil {
		return ok, err
	}

	if isKeyValue {
		return
	}

	return false, errors2.NewType(rv.Type(), reflect.TypeOf(value))

}

func (this *Struct) ValidateReflectValue(rv reflect.Value) (err error) {

	if len(this.Validator) != 0 {

		err = this.Validator.ValidateAny(rv.Elem().Interface())
		if err != nil {
			return err
		}

	}
	errs := errors2.Map{}

	for i, pf := range this.publicFields {

		// TODO ADD TAG??
		keys := pf.Names()
		var key string
		if len(keys) > 0 {
			key = keys[0]
		} else {
			key = fmt.Sprintf("field_%d", i)
		}

		err = pf.ValidateReflect(rv)
		if err != nil {
			errs[key] = err
		}
	}

	if len(errs) > 0 {
		return errs
	}

	return nil

}
