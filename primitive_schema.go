package binder

//
//import "github.com/alumigo/schema"
//
//func NewPrimitiveSchema(n schema.Schema) (Bind, bool, error) {
//
//	switch asserted := n.(type) {
//	case *schema.Primitive[string]:
//		return NewPrimitive[string](asserted)
//	case *schema.Primitive[bool]:
//		return NewPrimitive[bool](asserted)
//	case *schema.Primitive[int]:
//		return NewPrimitive[int](asserted)
//	case *schema.Primitive[int8]:
//		return NewPrimitive[int8](asserted)
//	case *schema.Primitive[int16]:
//		return NewPrimitive[int16](asserted)
//	case *schema.Primitive[int32]:
//		return NewPrimitive[int32](asserted)
//	case *schema.Primitive[int64]:
//		return NewPrimitive[int64](asserted)
//	case *schema.Primitive[uint]:
//		return NewPrimitive[uint](asserted)
//	case *schema.Primitive[uint8]:
//		return NewPrimitive[uint8](asserted)
//	case *schema.Primitive[uint16]:
//		return NewPrimitive[uint16](asserted)
//	case *schema.Primitive[uint32]:
//		return NewPrimitive[uint32](asserted)
//	case *schema.Primitive[uint64]:
//		return NewPrimitive[uint64](asserted)
//	case *schema.Primitive[float32]:
//		return NewPrimitive[float32](asserted)
//	case *schema.Primitive[float64]:
//		return NewPrimitive[float64](asserted)
//	default:
//		return nil, false, nil
//	}
//
//}
