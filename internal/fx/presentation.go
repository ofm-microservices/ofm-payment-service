package appfx

import (
	"context"
	"time"

	"payment-service/config"
	app "payment-service/internal/application"
	eventbroker "payment-service/internal/presentation/event_broker"
	events "payment-service/internal/presentation/event_broker/kafka"
	gatewaygrpc "payment-service/internal/presentation/grpc"

	"github.com/ofm-microservices/ofm-common/pkg/logging"
	"go.uber.org/fx"
)

// PresentationModule wires the gRPC adapter and Kafka background subscribers.
var PresentationModule = fx.Options(
	fx.Provide(
		ProvidePaymentIntentSubscriber,
		ProvidePaymentProjectionSubscriber,
		ProvideRecoverySubscriber,
		ProvideOnboardingGRPCServer,
	),
	fx.Invoke(
		InvokeSubscribePaymentIntent,
		InvokeSubscribePaymentProjection,
		InvokeSubscribeRecovery,
		InvokeRunOnboardingGRPCServer,
	),
)

// ProvideRecoverySubscriber constructs the payment-owned migration consumer.
func ProvideRecoverySubscriber(broker eventbroker.EventBroker, svc app.Service, cfg *config.Config, lg logging.Logger) (events.RecoverySubscriber, error) {
	return events.NewRecoverySubscriber(broker, svc, cfg.Kafka, lg)
}

// InvokeSubscribeRecovery starts payment recovery consumption during startup.
func InvokeSubscribeRecovery(lc fx.Lifecycle, sub events.RecoverySubscriber, lg logging.Logger) {
	var cancel context.CancelFunc
	lc.Append(fx.Hook{OnStart: func(context.Context) error {
		ctx, stop := context.WithCancel(context.Background())
		cancel = stop
		go func() {
			for ctx.Err() == nil {
				if err := sub.Subscribe(ctx); err != nil && ctx.Err() == nil {
					lg.Error("payment recovery consumer stopped; retrying", logging.Err(err))
					timer := time.NewTimer(time.Second)
					select {
					case <-ctx.Done():
						timer.Stop()
						return
					case <-timer.C:
					}
				}
			}
		}()
		return nil
	}, OnStop: func(context.Context) error {
		if cancel != nil {
			cancel()
		}
		return nil
	}})
}

// ProvidePaymentIntentSubscriber constructs the Kafka subscriber used to
// consume payment-intent commands.
func ProvidePaymentIntentSubscriber(broker eventbroker.EventBroker, service app.Service, cfg *config.Config, lg logging.Logger) (events.PaymentIntentSubscriber, error) {
	_ = lg
	return events.NewPaymentIntentSubscriber(broker, service, cfg.Kafka)
}

// ProvidePaymentProjectionSubscriber constructs the Kafka subscriber used to
// repair order-keyed payment projections.
func ProvidePaymentProjectionSubscriber(broker eventbroker.EventBroker, service app.Service, cfg *config.Config, lg logging.Logger) (events.PaymentProjectionSubscriber, error) {
	_ = lg
	return events.NewPaymentProjectionSubscriber(broker, service, cfg.Kafka)
}

// ProvideOnboardingGRPCServer constructs the onboarding gRPC server.
func ProvideOnboardingGRPCServer(service app.Service, cfg *config.Config, lg logging.Logger) (gatewaygrpc.Server, error) {
	return gatewaygrpc.NewServer(service, cfg.GRPC, lg)
}

// InvokeSubscribePaymentIntent starts the Kafka subscriber with the FX
// lifecycle.
func InvokeSubscribePaymentIntent(lc fx.Lifecycle, subscriber events.PaymentIntentSubscriber, cfg *config.Config, lg logging.Logger) {
	var cancel context.CancelFunc
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			runCtx, runCancel := context.WithCancel(context.Background())
			cancel = runCancel
			go func() {
				if err := subscriber.Subscribe(runCtx); err != nil && runCtx.Err() == nil {
					lg.Error("subscribe to payment intent commands failed", logging.Err(err))
				}
			}()
			lg.Info("payment-service initialized", logging.String("env", cfg.App.Env))
			return nil
		},
		OnStop: func(context.Context) error {
			if cancel != nil {
				cancel()
			}
			return nil
		},
	})
}

// InvokeSubscribePaymentProjection starts the Kafka payment projection subscriber
// with the FX lifecycle.
func InvokeSubscribePaymentProjection(lc fx.Lifecycle, subscriber events.PaymentProjectionSubscriber, cfg *config.Config, lg logging.Logger) {
	var cancel context.CancelFunc
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			runCtx, runCancel := context.WithCancel(context.Background())
			cancel = runCancel
			go func() {
				if err := subscriber.Subscribe(runCtx); err != nil && runCtx.Err() == nil {
					lg.Error("subscribe to payment projection repair jobs failed", logging.Err(err))
				}
			}()
			return nil
		},
		OnStop: func(context.Context) error {
			if cancel != nil {
				cancel()
			}
			return nil
		},
	})
}

// InvokeRunOnboardingGRPCServer starts and gracefully stops the onboarding gRPC server.
func InvokeRunOnboardingGRPCServer(lc fx.Lifecycle, srv gatewaygrpc.Server) {
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			go func() {
				if err := srv.Start(); err != nil {
					panic(err)
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error { return srv.Shutdown(ctx) },
	})
}
