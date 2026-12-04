package application

import (
	"context"
	"errors"
	"testing"

	"payment-service/internal/domain"
)

type intentRepoStub struct {
	created   domain.PaymentIntent
	updated   *domain.PaymentIntent
	updateErr error
	webhook   *domain.PaymentIntent
}

func (r *intentRepoStub) Create(_ context.Context, intent domain.PaymentIntent) (*domain.PaymentIntent, error) {
	r.created = intent
	return &intent, nil
}
func (r *intentRepoStub) GetByID(context.Context, string) (*domain.PaymentIntent, error) {
	return nil, domain.ErrIntentNotFound
}
func (r *intentRepoStub) GetByOrderID(context.Context, string) (*domain.PaymentIntent, error) {
	return nil, domain.ErrIntentNotFound
}
func (r *intentRepoStub) UpdateWebhookPaymentIntent(_ context.Context, orderID, providerID, status string) (*domain.PaymentIntent, error) {
	if r.webhook == nil {
		return nil, domain.ErrIntentNotFound
	}
	intent := *r.webhook
	intent.OrderID, intent.ProviderIntentID, intent.Status = orderID, providerID, status
	return &intent, nil
}
func (r *intentRepoStub) UpdateProviderDetails(_ context.Context, id, providerID, checkoutURL, status string) (*domain.PaymentIntent, error) {
	if r.updateErr != nil {
		return nil, r.updateErr
	}
	r.updated = &domain.PaymentIntent{IntentID: id, ProviderIntentID: providerID, CheckoutURL: checkoutURL, Status: status}
	return r.updated, nil
}
func (*intentRepoStub) UpdateStatus(context.Context, string, string) error      { return nil }
func (*intentRepoStub) UpdateCheckoutURL(context.Context, string, string) error { return nil }

type webhookRepoStub struct {
	exists bool
	err    error
}

func (*webhookRepoStub) Create(context.Context, domain.WebhookEvent) (*domain.WebhookEvent, error) {
	return nil, nil
}
func (r *webhookRepoStub) Exists(context.Context, string) (bool, error) { return r.exists, r.err }

type paymentReadStub struct{ upserted *domain.PaymentIntent }

func (r *paymentReadStub) Upsert(_ context.Context, intent *domain.PaymentIntent) error {
	r.upserted = intent
	return nil
}
func (*paymentReadStub) GetByOrderID(context.Context, string) (*domain.PaymentIntent, error) {
	return nil, domain.ErrIntentNotFound
}

type paymentBrokerStub struct{ subjects []string }

func (r *paymentBrokerStub) Publish(_ context.Context, subject string, _ []byte) error {
	r.subjects = append(r.subjects, subject)
	return nil
}
func (*paymentBrokerStub) Subscribe(context.Context, string, MessageHandler) error { return nil }
func (*paymentBrokerStub) Close()                                                  {}

func TestCreateFakeIntentPersistsProviderDetails(t *testing.T) {
	intents := &intentRepoStub{}
	read := &paymentReadStub{}
	svc := &service{intents: intents, read: read, fakeStripe: true}
	result, err := svc.CreateIntent(context.Background(), CreateIntentCommand{
		IntentID: "intent-1", OrderID: "order-1", Provider: "fake-stripe", AmountCents: 1200, Currency: "USD",
	})
	if err != nil {
		t.Fatalf("CreateIntent: %v", err)
	}
	if result.ProviderIntentID == "" || intents.updated == nil || intents.updated.ProviderIntentID != result.ProviderIntentID {
		t.Fatalf("provider intent ID was not persisted: result=%+v updated=%+v", result, intents.updated)
	}
	if read.upserted == nil || read.upserted.ProviderIntentID != result.ProviderIntentID {
		t.Fatalf("read model missing provider intent ID: %+v", read.upserted)
	}
}

func TestCreateFakeIntentReturnsProviderDetailsPersistenceError(t *testing.T) {
	wantErr := errors.New("database unavailable")
	svc := &service{intents: &intentRepoStub{updateErr: wantErr}, read: &paymentReadStub{}, fakeStripe: true}
	if _, err := svc.CreateIntent(context.Background(), CreateIntentCommand{IntentID: "intent-1", OrderID: "order-1"}); !errors.Is(err, wantErr) {
		t.Fatalf("CreateIntent error = %v, want %v", err, wantErr)
	}
}

func TestDuplicateWebhookRepublishesPaymentOutcome(t *testing.T) {
	broker := &paymentBrokerStub{}
	svc := &service{
		intents:  &intentRepoStub{webhook: &domain.PaymentIntent{IntentID: "intent-1", OrderID: "order-1"}},
		webhooks: &webhookRepoStub{exists: true},
		read:     &paymentReadStub{},
		broker:   broker,
	}
	err := svc.HandleWebhook(context.Background(), WebhookCommand{
		EventID: "evt-1", SagaID: "saga-1", OrderID: "order-1", ProviderIntentID: "pi_fake_1", Status: domain.PaymentStatusCaptured,
	})
	if err != nil {
		t.Fatalf("HandleWebhook: %v", err)
	}
	if len(broker.subjects) != 1 || broker.subjects[0] != "payment.order_payment_succeeded" {
		t.Fatalf("published subjects = %v, want payment success event", broker.subjects)
	}
}
