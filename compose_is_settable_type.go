package binder

type ComposeIsSettableType[T any] struct {
}

func (this *ComposeIsSettableType[T]) IsSettable(value any) (ok bool) {

	_, ok = value.(*T)
	return ok
}
