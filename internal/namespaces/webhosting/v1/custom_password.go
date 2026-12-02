package webhosting

import (
	"context"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/passwordgenerator"
	"github.com/scaleway/scaleway-sdk-go/api/webhosting/v1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

func databaseUserCreateBuilder(c *core.Command) *core.Command {
	type responseCustom struct {
		*webhosting.DatabaseUser
		Password string `json:"password,omitempty"`
	}

	passwordgenerator.ConfigureArg(c.ArgSpecs.GetByName("password"))

	c.Run = func(ctx context.Context, argsI any) (any, error) {
		api := webhosting.NewDatabaseAPI(core.ExtractClient(ctx))
		req := argsI.(*webhosting.DatabaseAPICreateDatabaseUserRequest)

		generated := req.Password == ""
		var err error
		req.Password, err = passwordgenerator.Resolve(req.Password)
		if err != nil {
			return nil, err
		}

		user, err := api.CreateDatabaseUser(req, scw.WithContext(ctx))
		if err != nil {
			return nil, err
		}

		result := responseCustom{DatabaseUser: user}
		if generated {
			result.Password = req.Password
		}

		return result, nil
	}

	return c
}

func databaseUserChangePasswordBuilder(c *core.Command) *core.Command {
	type responseCustom struct {
		*webhosting.DatabaseUser
		Password string `json:"password,omitempty"`
	}

	passwordgenerator.ConfigureArg(c.ArgSpecs.GetByName("password"))

	c.Run = func(ctx context.Context, argsI any) (any, error) {
		api := webhosting.NewDatabaseAPI(core.ExtractClient(ctx))
		req := argsI.(*webhosting.DatabaseAPIChangeDatabaseUserPasswordRequest)

		generated := req.Password == ""
		var err error
		req.Password, err = passwordgenerator.Resolve(req.Password)
		if err != nil {
			return nil, err
		}

		user, err := api.ChangeDatabaseUserPassword(req, scw.WithContext(ctx))
		if err != nil {
			return nil, err
		}

		result := responseCustom{DatabaseUser: user}
		if generated {
			result.Password = req.Password
		}

		return result, nil
	}

	return c
}

func ftpAccountCreateBuilder(c *core.Command) *core.Command {
	type responseCustom struct {
		*webhosting.FtpAccount
		Password string `json:"password,omitempty"`
	}

	passwordgenerator.ConfigureArg(c.ArgSpecs.GetByName("password"))

	c.Run = func(ctx context.Context, argsI any) (any, error) {
		api := webhosting.NewFtpAccountAPI(core.ExtractClient(ctx))
		req := argsI.(*webhosting.FtpAccountAPICreateFtpAccountRequest)

		generated := req.Password == ""
		var err error
		req.Password, err = passwordgenerator.Resolve(req.Password)
		if err != nil {
			return nil, err
		}

		account, err := api.CreateFtpAccount(req, scw.WithContext(ctx))
		if err != nil {
			return nil, err
		}

		result := responseCustom{FtpAccount: account}
		if generated {
			result.Password = req.Password
		}

		return result, nil
	}

	return c
}

func mailAccountCreateBuilder(c *core.Command) *core.Command {
	type responseCustom struct {
		*webhosting.MailAccount
		Password string `json:"password,omitempty"`
	}

	passwordgenerator.ConfigureArg(c.ArgSpecs.GetByName("password"))

	c.Run = func(ctx context.Context, argsI any) (any, error) {
		api := webhosting.NewMailAccountAPI(core.ExtractClient(ctx))
		req := argsI.(*webhosting.MailAccountAPICreateMailAccountRequest)

		generated := req.Password == ""
		var err error
		req.Password, err = passwordgenerator.Resolve(req.Password)
		if err != nil {
			return nil, err
		}

		account, err := api.CreateMailAccount(req, scw.WithContext(ctx))
		if err != nil {
			return nil, err
		}

		result := responseCustom{MailAccount: account}
		if generated {
			result.Password = req.Password
		}

		return result, nil
	}

	return c
}

func mailAccountChangePasswordBuilder(c *core.Command) *core.Command {
	type responseCustom struct {
		*webhosting.MailAccount
		Password string `json:"password,omitempty"`
	}

	passwordgenerator.ConfigureArg(c.ArgSpecs.GetByName("password"))

	c.Run = func(ctx context.Context, argsI any) (any, error) {
		api := webhosting.NewMailAccountAPI(core.ExtractClient(ctx))
		req := argsI.(*webhosting.MailAccountAPIChangeMailAccountPasswordRequest)

		generated := req.Password == ""
		var err error
		req.Password, err = passwordgenerator.Resolve(req.Password)
		if err != nil {
			return nil, err
		}

		account, err := api.ChangeMailAccountPassword(req, scw.WithContext(ctx))
		if err != nil {
			return nil, err
		}

		result := responseCustom{MailAccount: account}
		if generated {
			result.Password = req.Password
		}

		return result, nil
	}

	return c
}
