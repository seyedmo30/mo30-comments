package commands

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/console"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

type CreateAdmin struct{}

func (*CreateAdmin) Name() string        { return "admins:create" }
func (*CreateAdmin) Description() string { return "Create an administrator account" }

type adminInput struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (f *adminInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password),
	)
}

func (*CreateAdmin) Run(ctx context.Context, c *console.Console) error {
	name, err := c.Ask(ctx, "Administrator name", console.Required())
	if err != nil {
		return err
	}
	email, err := c.Ask(ctx, "Administrator email", console.Required())
	if err != nil {
		return err
	}
	password, err := c.Secret(ctx, "Administrator password", console.Required())
	if err != nil {
		return err
	}
	confirmation, err := c.Secret(ctx, "Confirm password", console.Required())
	if err != nil {
		return err
	}
	if password != confirmation {
		return errors.New("passwords do not match")
	}
	input := adminInput{Name: strings.TrimSpace(name), Email: strings.ToLower(strings.TrimSpace(email)), Password: password}
	invalid, err := validation.Validate(ctx, &input)
	if err != nil {
		return err
	}
	if len(invalid) > 0 {
		return fmt.Errorf("%s: %s", invalid[0].Field, invalid[0].Messages[0])
	}
	hashed, err := hash.Make(ctx, input.Password)
	if err != nil {
		return err
	}
	user := models.User{Name: input.Name, Email: input.Email, Password: hashed, Role: "admin"}
	if err := model.Create(ctx, &user); err != nil {
		return err
	}
	c.Success("Administrator created.")
	return nil
}
