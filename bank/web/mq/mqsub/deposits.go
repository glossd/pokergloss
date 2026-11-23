package mqsub

import (
	"context"
	"github.com/glossd/pokergloss/bank/domain"
	"github.com/glossd/pokergloss/bank/services"
	"github.com/glossd/pokergloss/bank/web"
	"github.com/glossd/pokergloss/gomq/mqbank"
	log "github.com/sirupsen/logrus"
)

func SubscribeToDeposits() {
	err := mqbank.PullDeposits("", func(ctx context.Context, r *mqbank.DepositRequest) error {
		log.Tracef("Received deposit: %v", r)
		operation, err := web.ToOperation(r)
		if err != nil {
			return err
		}
		if operation.Type == domain.Deposit {
			return services.Deposit(ctx, operation)
		} else if operation.Type == domain.DepositCoins {
			return services.DepositCoins(ctx, operation)
		}
		log.Errorf("No such deposit operation type: %s", operation.Type)
		return nil
	})
	if err != nil {
		log.Fatalf("Couldn't subscribe with pubsub client: %s", err)
	}
}

// this topic was added to cryptobank after this service was archived.
func SubscribeToMultiDeposits() {
	err := mqbank.PullMultiDeposits("", func(ctx context.Context, r *mqbank.MultiDeposit) error {
		for _, deposit := range r.Deposits {
			// instead of using mongo transactions as in cryptobank,
			// split and feed each one to the single deposit queue
			log.Tracef("Received deposit: %v", r)

			err := mqbank.Deposit(&mqbank.DepositRequest{
				Chips:       deposit.Amount,
				Reason:      r.Service,
				Description: deposit.Description,
				UserId:      deposit.UserId,
			})
			if err != nil {
				// todo switch to batch requests if ever return to PubSub to avoid losing deposits
				log.Errorf("Failed to send deposit operation %+v: %s", deposit, err)
			}
		}
		return nil
	})
	if err != nil {
		log.Fatalf("Couldn't subscribe with pubsub client: %s", err)
	}
}
