package binder

import (
	"slices"

	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	"github.com/alumigo/schema"
)

type Any struct {
	*schema.Any

	conversions conversion.ConversionsAny
	ComposeValidatorAny
	ComposeIsSettableType[any]
}

func NewAny(n schema.Schema) (Bind, bool, error) {

	asserted, ok := n.(*schema.Any)
	if !ok {
		return nil, false, nil
	}

	result := &Any{
		Any: asserted,
	}
	result.ComposeTraverseSelf.Schema = result

	return result, true, nil

}

//func (this *Any) Option(options ...schema.Option) error {
//
//	return schema.Observers(options).Observe(this)
//}
//
//func (this *Any) OptionRecursive(options ...schema.Option) error {
//
//	return this.Option(options...)
//
//}

//func (this *Any) Traverse(fn func(schema.Schema)) {
//
//	fn(this)
//
//}

func (this *Any) ValidateAny(target any) error {

	if len(this.Validator) == 0 {
		return nil
	}

	return this.Validator.ValidateAny(target)
}

func (this *Any) AddConversions(conversions []conversion.ConversionAny) {

	this.conversions.AddAny(conversions)
	this.conversions = slices.Clip(conversion.FilterResultFromValue(this.conversions, this.Any.Create(), func(conversionAny conversion.ConversionAny, a any) bool {
		_, ok := conversionAny.(conversion.Conversion[any, any])
		return ok
	}))
}

func (this *Any) Set(rv *any, value container.GetAny) (bool, error) {

	result := value.GetAny()

	converted, ok, err := this.conversions.ConvertAny(result)
	if err != nil {
		return false, err
	}
	if ok {
		result = converted
	}

	err = this.ValidateAny(result)
	if err != nil {
		return false, err
	}

	*rv = result
	return true, nil

}

func (this *Any) SetAny(rv any, value container.GetAny) (bool, error) {

	return this.Set(rv.(*any), value)
}

func (this *Any) ConcreteNode() schema.Schema {

	return this
}
