// Package docs 占位 Swagger 文档（初版演示）。
package docs

import "github.com/swaggo/swag"

const docTemplate = `{
    "swagger": "2.0",
    "info": {
        "title": "商户分佣系统 API",
        "description": "初版演示接口",
        "version": "0.1"
    },
    "host": "localhost:8080",
    "basePath": "/api",
    "paths": {}
}`

var SwaggerInfo = &swag.Spec{
	Version:          "0.1",
	Host:             "localhost:8080",
	BasePath:         "/api",
	Title:            "商户分佣系统 API",
	Description:      "初版演示接口",
	InfoInstanceName: "swagger",
	SwaggerTemplate:  docTemplate,
}

func init() {
	swag.Register(SwaggerInfo.InstanceName(), SwaggerInfo)
}
