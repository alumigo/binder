module github.com/alumigo/binder

go 1.27

replace (
	github.com/alumigo/binder => ../binder
	github.com/alumigo/container => ../container
	github.com/alumigo/content_type => ../content_type
	github.com/alumigo/conversion => ../conversion
	github.com/alumigo/errors => ../errors
	github.com/alumigo/function => ../function
	github.com/alumigo/http_binder => ../http_binder
	github.com/alumigo/http_server => ../http_server
	github.com/alumigo/number => ../number
	github.com/alumigo/openapi => ../openapi
	github.com/alumigo/schema => ../schema
	github.com/alumigo/sonic => ../sonic
	github.com/alumigo/strings => ../strings
	github.com/alumigo/template => ../template
	github.com/alumigo/translator => ../translator
	github.com/alumigo/types => ../types
	github.com/alumigo/validator => ../validator
	github.com/alumigo/wrapper => ../wrapper
)

require (
	github.com/IBM/fp-go v1.1.84
	github.com/alumigo/container v0.0.0-00010101000000-000000000000
	github.com/alumigo/conversion v1.0.0
	github.com/alumigo/errors v0.0.0-00010101000000-000000000000
	github.com/alumigo/function v1.0.0
	github.com/alumigo/schema v0.0.0-00010101000000-000000000000
	github.com/alumigo/sonic v0.0.0-00010101000000-000000000000
	github.com/alumigo/types v0.0.0-00010101000000-000000000000
	github.com/alumigo/validator v1.0.0-00010101000000-000000000000
	github.com/bytedance/sonic v1.15.4
	github.com/fatih/structtag v1.2.0
	github.com/gookit/goutil v0.8.6
	github.com/samber/lo v1.53.0
	github.com/stretchr/testify v1.12.1
	github.com/zolstein/sync-map v0.1.0
)

require (
	github.com/alumigo/number v1.0.0 // indirect
	github.com/bytedance/gopkg v0.1.4 // indirect
	github.com/bytedance/sonic/loader v0.5.2 // indirect
	github.com/cloudwego/base64x v0.1.7 // indirect
	github.com/klauspost/cpuid/v2 v2.4.0 // indirect
	github.com/twitchyliquid64/golang-asm v0.15.1 // indirect
	github.com/xhit/go-str2duration/v2 v2.2.0 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
	golang.org/x/arch v0.32.0 // indirect
	golang.org/x/sys v0.49.0 // indirect
	golang.org/x/text v0.43.0 // indirect
)
