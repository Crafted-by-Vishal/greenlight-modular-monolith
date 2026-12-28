package contracts

import (
	"errors"
	"fmt"
	mailerContract "greenlight/modules/mailer/api/contract"
	tokensContract "greenlight/modules/tokens/api/contract"
	usersContract "greenlight/modules/users/api/contract"
)

type Contracts struct {
	usersContract.UsersContract
	tokensContract.TokensContract
	mailerContract.MailerContract
}

func (c *Contracts) Verify() error {
	var err error

	// verify all module-contracts are not nil

	if c.UsersContract == nil {
		err = errors.Join(err, fmt.Errorf("movies module not registered"))
	}
	if c.TokensContract == nil {
		err = errors.Join(err, fmt.Errorf("tokens module not registered"))
	}
	if c.MailerContract == nil {
		err = errors.Join(err, fmt.Errorf("mailer module not registered"))
	}

	return err
}
