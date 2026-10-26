package binder

import (
	"reflect"
	"slices"

	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	"github.com/alumigo/schema"
	"github.com/gookit/goutil/arrutil"
)

type PrimitiveReflect struct {
	*schema.Primitive

	conversions conversion.ConversionsAny
	ComposeValidatorAny
}

func NewPrimitiveReflect(n schema.Schema) (Bind, bool, error) {

	asserted, ok := n.(*schema.Primitive)
	if !ok {
		return nil, false, nil
	}

	result := &PrimitiveReflect{
		Primitive: asserted,
	}
	result.Primitive.ComposeTraverseSelf.Schema = result

	return result, true, nil
	//
	//switch asserted := n.(type) {
	//case *schema.Primitive:
	//	return newPrimitiveReflect[string](asserted)
	//case *schema.Primitive[bool]:
	//	return newPrimitiveReflect[bool](asserted)
	//case *schema.Primitive[int]:
	//	return NewPrimitive[int](asserted)
	//case *schema.Primitive[int8]:
	//	return newPrimitiveReflect[int8](asserted)
	//case *schema.Primitive[int16]:
	//	return newPrimitiveReflect[int16](asserted)
	//case *schema.Primitive[int32]:
	//	return newPrimitiveReflect[int32](asserted)
	//case *schema.Primitive[int64]:
	//	return newPrimitiveReflect[int64](asserted)
	//case *schema.Primitive[uint]:
	//	return newPrimitiveReflect[uint](asserted)
	//case *schema.Primitive[uint8]:
	//	return newPrimitiveReflect[uint8](asserted)
	//case *schema.Primitive[uint16]:
	//	return newPrimitiveReflect[uint16](asserted)
	//case *schema.Primitive[uint32]:
	//	return newPrimitiveReflect[uint32](asserted)
	//case *schema.Primitive[uint64]:
	//	return newPrimitiveReflect[uint64](asserted)
	//case *schema.Primitive[float32]:
	//	return newPrimitiveReflect[float32](asserted)
	//case *schema.Primitive[float64]:
	//	return newPrimitiveReflect[float64](asserted)
	//default:
	//	return nil, false, nil
	//}

	//asserted, ok := n.(*schema.Interface)
	//if !ok {
	//	return nil, false, nil
	//}
	//
	//result := &PrimitiveReflect{
	//	Interface: asserted,
	//}
	//result.Interface.ComposeTraverseSelf.Schema = result
	//
	//return result, true, nil
}

//func newPrimitiveReflect[T types.Primitive](Schema *schema.Primitive[T]) (Bind, bool, error) {
//
//	return &PrimitiveReflect[T]{
//		Primitive: Schema,
//	}, true, nil
//}

func (this *PrimitiveReflect) Option(options ...schema.Traverser) error {

	return schema.Observers(options).Observe(this)
}

func (this *PrimitiveReflect) OptionRecursive(options ...schema.Traverser) error {

	return this.Option(options...)

}

//func (this *PrimitiveReflect) Traverse(fn schema.Option) error {
//
//	fn(this)
//
//}

func (this *PrimitiveReflect) AddConversions(conversions []conversion.ConversionAny) {

	this.conversions.AddAny(conversions)
	this.conversions = slices.Clip(arrutil.Filter(this.conversions, func(v conversion.ConversionAny) bool {

		_, ok := this.getDirect(container.NewValue[any](v.ZeroTargetAny()))
		return ok

		//Type := reflect.TypeOf(v.ZeroTargetAny())
		//
		//if Type == nil {
		//	Type = reflect.TypeOf(new(v.ZeroTargetAny()))
		//}
		//
		//return false
		//return this.Interface.Implement(Type)
	}))
}

func (this *PrimitiveReflect) SetAny(rv any, value container.GetAny) (bool, error) {

	data, ok, err := this.getConversion(value)
	if err != nil {
		return false, err
	}

	if !ok {
		data, ok = this.getDirect(value)
	}

	if !ok {
		return false, nil
	}

	err = this.ValidateAny(data)
	if err != nil {
		return false, err
	}

	reflect.ValueOf(rv).Elem().Set(reflect.ValueOf(data))

	return true, nil
}

func (this *PrimitiveReflect) getConversion(value container.GetAny) (any, bool, error) {

	if len(this.conversions) == 0 {
		return nil, false, nil
	}

	return this.conversions.ConvertAny(value.GetAny())

}

func (this *PrimitiveReflect) getDirect(value container.GetAny) (any, bool) {

	data := value.GetAny()
	if this.Primitive.Type() == reflect.TypeOf(data) {

		return data, true
	}

	return nil, false

	//data, ok := value.GetAny().(T)
	//return data, ok
	//
	//result, ok, err := this.conversions.ConvertAny(value.GetAny())
	//if err != nil {
	//	return false, err
	//}
	//
	//if !ok {
	//	result = value.GetAny()
	//
	//	//resultType := reflect.TypeOf(result)
	//	//if !this.Interface.Implement(resultType) {
	//	//	return false, errors.NewType(this.Interface.Type(), resultType)
	//	//}
	//}
	//
	//err = this.ValidateAny(result)
	//if err != nil {
	//	return false, err
	//}
	//
	//reflect.ValueOf(rv).Elem().Set(reflect.ValueOf(result))
	//
	//return true, nil
}

func (this *PrimitiveReflect) IsSettable(value any) (ok bool) {

	//_, ok = value.(*T)
	//if ok {
	//	return ok
	//}

	if PointerTo(this.Type(), value) {
		return true
	}

	//reflect.ValueOf(value)

	//return reflect.TypeOf(value) == reflect.PointerTo(this.Interface.Type())
	return false

}

func (this *PrimitiveReflect) ConcreteNode() schema.Schema {

	return this
}
