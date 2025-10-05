package tranapp

import (
	"net/http"

	"github.com/simonasgal/golabsvc/app/sdk/auth"
	"github.com/simonasgal/golabsvc/app/sdk/authclient"
	"github.com/simonasgal/golabsvc/app/sdk/mid"
	"github.com/simonasgal/golabsvc/business/domain/productbus"
	"github.com/simonasgal/golabsvc/business/domain/userbus"
	"github.com/simonasgal/golabsvc/business/sdk/sqldb"
	"github.com/simonasgal/golabsvc/foundation/logger"
	"github.com/simonasgal/golabsvc/foundation/web"
	"github.com/jmoiron/sqlx"
)

// Config contains all the mandatory systems required by handlers.
type Config struct {
	Log        *logger.Logger
	DB         *sqlx.DB
	UserBus    userbus.ExtBusiness
	ProductBus *productbus.Business
	AuthClient *authclient.Client
}

// Routes adds specific routes for this group.
func Routes(app *web.App, cfg Config) {
	const version = "v1"

	authen := mid.Authenticate(cfg.AuthClient)
	transaction := mid.BeginCommitRollback(cfg.Log, sqldb.NewBeginner(cfg.DB))
	ruleAdmin := mid.Authorize(cfg.AuthClient, auth.RuleAdminOnly)

	api := newApp(cfg.UserBus, cfg.ProductBus)

	app.HandlerFunc(http.MethodPost, version, "/tranexample", api.create, authen, ruleAdmin, transaction)
}
