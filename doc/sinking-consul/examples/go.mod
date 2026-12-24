module example.com/sinking-consul-demo

go 1.23.3

require github.com/SinKingCloud/sinking-go/sinking-consul/client v0.0.0

require (
	github.com/BurntSushi/toml v1.6.0 // indirect
	github.com/magiconair/properties v1.19.0 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	gopkg.in/ini.v1 v1.68.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

replace github.com/SinKingCloud/sinking-go/sinking-consul/client => ../../../sinking-consul/client
