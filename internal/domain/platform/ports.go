package platform

import "context"

type Connector interface {
	Catalog() []Provider
	Execute(context.Context, ActionRequest) (ActionResult, error)
}

type PaymentGateway interface {
	CreateCheckout(context.Context, CheckoutIntent) (CheckoutSession, error)
	VerifyWebhook(context.Context, []byte, string) (PaymentEvent, error)
}

type Store interface {
	Products(context.Context) ([]Product, error)
	SaveProduct(context.Context, Product) error
	ImportProducts(context.Context, []Product) error
	Orders(context.Context) ([]Order, error)
	CreateOrder(context.Context, Order) (Order, error)
	GetOrder(context.Context, string) (Order, error)
	ReserveCheckout(context.Context, string) (CheckoutIntent, error)
	AttachCheckout(context.Context, string, CheckoutSession) error
	PayDemoOrder(context.Context, string) (Order, error)
	ApplyPayment(context.Context, PaymentEvent) (bool, error)
	Executions(context.Context) ([]Execution, error)
	SaveExecution(context.Context, Execution) error
	Webhooks(context.Context) ([]WebhookReceipt, error)
}
