package apierror

const (
	CodeValidation         = 40000
	CodeInvalidAdminToken  = 40001
	CodeLoginTaken         = 40002
	CodeMalformedRequest   = 40003
	CodeUnauthenticated    = 40100
	CodeInvalidCredentials = 40101
	CodeSessionExpired     = 40102
	CodeSessionRevoked     = 40103
	CodeAccessDenied       = 40300
	CodeDocumentNotFound   = 40400
	CodeMethodNotAllowed   = 40500
	CodeInternal           = 50000
	CodeNotImplemented     = 50100
)
