package binder

import (
	"errors"
	"reflect"
	"slices"

	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	errors2 "github.com/alumigo/errors"
	"github.com/alumigo/schema"
	"github.com/samber/lo"
)

type StructReflect struct {
	schema.StructSchema

	conversions conversion.ConversionsAny
	ComposeValidatorAny
	fields       []Field
	publicFields []Field
}

func NewStructReflect(n schema.Schema) (Bind, bool, error) {

	structNode, ok := n.(schema.StructSchema)
	if !ok {
		return nil, false, nil
	}

	result := &StructReflect{
		StructSchema: structNode,
	}

	for _, nodeF := range structNode.Fields(true) {

		bindField, ok2, err := NewFieldReflect(nodeF)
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

//func (this *StructReflect) Option(visitors ...schema.Option) error {
//
//	return schema.Observers(visitors).Observe(this)
//
//}
//
//func (this *StructReflect) OptionRecursive(options ...schema.Option) error {
//
//	err := this.Option(options...)
//	if err != nil {
//		return err
//	}
//
//	for _, field := range this.fields {
//
//		if field == nil {
//			continue
//		}
//
//		err = field.OptionRecursive(options...)
//		if err != nil {
//			return err
//		}
//	}
//
//	return err
//}

//func (this *StructReflect) Traverse(fn schema.Traverser) {
//
//	fn(this)
//	this.TraverseFields(fn)
//
//}
//
//func (this *StructReflect) TraverseFields(fn schema.Traverser) {
//
//	for _, field := range this.fields {
//
//		if field == nil {
//			continue
//		}
//
//		field.Traverse(fn)
//	}
//
//}

func (this *StructReflect) Traverse(fn schema.Traverser) error {

	err := fn(this)
	if err != nil {
		return err
	}

	return this.TraverseFields(fn)

}

func (this *StructReflect) TraverseFields(fn schema.Traverser) (err error) {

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

func (this *StructReflect) ConcreteNode() schema.Schema {

	return this
}

func (this *StructReflect) FieldIndexes() (result []int) {

	for i, field := range this.publicFields {

		if field != nil {
			result = append(result, i)
		}
	}

	return
}

func (this *StructReflect) Fields(onlyExported bool) []schema.Field {

	return lo.Map(this.FieldsBinder(onlyExported), func(item Field, index int) schema.Field {
		return item
	})
}

func (this *StructReflect) FieldsBinder(onlyExported bool) []Field {

	fields := this.publicFields

	if onlyExported {
		fields = lo.Filter(fields, func(item Field, index int) bool {
			return item.Field().IsExported()
		})
	}

	return fields
}

func (this *StructReflect) Field(index int) schema.Field {

	return this.FieldBinder(index)
}

func (this *StructReflect) FieldBinder(index int) Field {

	return this.fields[index]
}

func (this *StructReflect) AddConversions(conversions []conversion.ConversionAny) {

	this.conversions.AddAny(conversions)
	this.conversions = slices.Clip(conversion.FilterResultFromValue(this.conversions, this.Create(), nil))
}

func (this *StructReflect) IsSettable(value any) bool {

	return PointerTo(this.Type(), value)

}

func (this *StructReflect) setIterator(target reflect.Value, sourceKeyValue container.MapGetAny) (bool, error) {

	//sourceKeyValue, ok := value.(container.MapGetAny)
	//if !ok {
	//	//return false, errors2.NewTypeFromValue(sourceKeyValue, value)
	//	return false, nil
	//}

	var ok bool
	var oks bool
	errs := errors2.Map{}

	for i, pf := range this.publicFields {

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

		field := this.publicFields[i]
		if result != nil {

			ok, err = field.SetReflect(target, result)
			if err != nil {
				errs[tag] = err
				continue
			}
		}

		err = field.ValidateReflect(target)
		if err != nil {
			errs[tag] = err
		}

		oks = oks || ok
	}

	if len(errs) > 0 {
		return false, errs
	}

	//err := this.ValidateReflectValue(target.Elem())

	return oks /*&& err == nil,*/, nil
}

func (this *StructReflect) setConverted(rv reflect.Value, value container.GetAny) (bool, error) {

	if len(this.conversions) == 0 {
		return false, nil
	}

	result, ok, err := this.conversions.ConvertAny(value.GetAny())
	if !ok || err != nil {
		return ok, err
	}
	//if !ok {
	//	return false, nil
	//}

	//if !ok {
	//	return this.SetIterator(rv, value)
	//}

	//err = this.Validator.ValidateAny(result)
	//if err != nil {
	//	return false, err
	//}

	rv.Elem().Set(reflect.ValueOf(result))
	return true, nil
}

func (this *StructReflect) setDirect(rv reflect.Value, value container.GetAny) (bool, error) {

	data := value.GetAny()

	//if len(this.conversions) == 0 {
	//
	//	return false, nil
	//}
	//
	//result, ok, err := this.conversions.ConvertAny(value.GetAny())
	//if !ok || err != nil {
	//	return ok, err
	//}
	//if !ok {
	//	return false, nil
	//}

	//if !ok {
	//	return this.SetIterator(rv, value)
	//}

	//err = this.Validator.ValidateAny(result)
	//if err != nil {
	//	return false, err
	//}

	if this.Type() == reflect.TypeOf(data) {

		rv.Elem().Set(reflect.ValueOf(data))
		return true, nil
	}

	return false, nil
}

func (this *StructReflect) SetAny(target any, value container.GetAny) (bool, error) {

	return this.SetReflect(reflect.ValueOf(target), value)

}

func (this *StructReflect) SetReflect(rv reflect.Value, value container.GetAny) (ok bool, err error) {

	//if len(this.conversions) > 0 {

	//return this.setConverted(rv, value)
	//}

	ok, err = this.setConverted(rv, value)
	if err != nil {
		return false, err
	}

	var isIterable bool
	if !ok {

		var mapped container.MapGetAny
		mapped, isIterable = value.(container.MapGetAny)

		if isIterable {
			ok, err = this.setIterator(rv, mapped)
			if err != nil {
				return false, err
			}
		}
	}

	if !ok {
		ok, err = this.setDirect(rv, value)
		if err != nil {
			return false, err
		}
	}

	if ok {
		err = this.ValidateReflectValue(rv.Elem())
		return err == nil, err
	}

	// if container is iterable, treat not 'ok' as empty value instead of error
	if isIterable {
		return false, nil
	}

	return false, errors2.NewType(rv.Type(), reflect.TypeOf(value))

}

func (this *StructReflect) ValidateReflectValue(rv reflect.Value) error {

	if len(this.Validator) == 0 {
		return nil
	}

	return this.Validator.ValidateAny(rv.Interface())
}
