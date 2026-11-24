package binder

import (
	"encoding/json"
	"reflect"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/alumigo/conversion"
	"github.com/alumigo/http_server/data"
	"github.com/alumigo/schema"
	"github.com/bytedance/sonic"
)

var (
	benchmarkBinder Bind
	once            sync.Once
)

func BindFactoryBenchmark() Bind {
	once.Do(func() {
		N, ok := schema.NewStruct(reflect.TypeOf(TestStructRegistered{}))
		if !ok {
			panic("failed to construct StructRegisteredTest")
		}

		str, ok, err := autoResolve(N)
		if err != nil {
			panic(err)
		}
		if !ok {
			panic("failed to construct StructRegisteredTest")
		}

		err = str.Traverse(OptionTagKey([]string{"json"}))
		if err != nil {
			panic(err)
		}

		_ = str.Traverse(func(n schema.Schema) error {
			bind, ok := n.(Bind)
			if ok {
				bind.AddConversions(conversion.Json()...)
			}
			return nil
		})

		benchmarkBinder = str
	})
	return benchmarkBinder
}

func BenchmarkBind(b *testing.B) {

	benchStr := BindFactoryBenchmark()

	runtime.GC()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {

		instance := &TestStructRegistered{}
		src, _ := data.NewJsonDefault(testBasic)
		_, _ = benchStr.SetAny(instance, src)
	}
	b.StopTimer()
	b.ReportMetric(float64(b.N)/(float64(b.Elapsed())/float64(time.Second)), "iter/sec")
}

func BenchmarkBindStaticJson(b *testing.B) {

	benchStr := BindFactoryBenchmark()
	src, _ := data.NewJsonDefault(testBasic)

	runtime.GC()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {

		instance := &TestStructRegistered{}
		_, _ = benchStr.SetAny(instance, src)
	}
	b.StopTimer()
	b.ReportMetric(float64(b.N)/(float64(b.Elapsed())/float64(time.Second)), "iter/sec")
}

func BenchmarkNative(b *testing.B) {

	runtime.GC()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {

		instance := &TestStructRegistered{}
		_ = json.Unmarshal(testBasic, instance)

	}
	b.StopTimer()
	b.ReportMetric(float64(b.N)/(float64(b.Elapsed())/float64(time.Second)), "iter/sec")
}

func BenchmarkSonic(b *testing.B) {

	runtime.GC()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {

		instance := &TestStructRegistered{}
		_ = sonic.Unmarshal(testBasic, instance)

	}
	b.StopTimer()
	b.ReportMetric(float64(b.N)/(float64(b.Elapsed())/float64(time.Second)), "iter/sec")
}
