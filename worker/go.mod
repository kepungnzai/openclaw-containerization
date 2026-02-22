module github.com/openclaw/openclaw-containerized/worker

go 1.21

require (
	github.com/Azure/azure-sdk-for-go/sdk/azidentity v1.5.1
	github.com/Azure/azure-sdk-for-go/sdk/messaging/azservicebus v1.7.1
	github.com/openclaw/openclaw-containerized/backend v0.0.0
)

replace github.com/openclaw/openclaw-containerized/backend => ../../backend
