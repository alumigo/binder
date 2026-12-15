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

func NewAny(n schema.Schema) (BinderAny, bool, error) {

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

func (this *Any) AddConversions(conversions ...conversion.ConversionAny) {

	this.conversions.AddAny(conversions...)
	this.conversions = slices.Clip(conversion.FilterResultFromValue(this.conversions, this.Any.Create(), func(conversionAny conversion.ConversionAny, a any) bool {
		_, ok := conversionAny.(conversion.Conversion[any, any])
		return ok
	}))
}

func (this *Any) SetPointer(target *any, value container.GetAny) (bool, error) {

	val, err := this.conversions.ConvertAnyOrOriginal(value.GetAny())
	if err != nil {
		return false, err
	}

	*target = val
	return true, nil

}

func (this *Any) SetAny(rv any, value container.GetAny) (bool, error) {

	return this.SetPointer(rv.(*any), value)
}

func (this *Any) ConcreteNode() schema.Schema {

	return this
}
