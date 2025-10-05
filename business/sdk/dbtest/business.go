package dbtest

import (
	"time"

	"github.com/simonasgal/golabsvc/business/domain/auditbus"
	"github.com/simonasgal/golabsvc/business/domain/auditbus/stores/auditdb"
	"github.com/simonasgal/golabsvc/business/domain/homebus"
	"github.com/simonasgal/golabsvc/business/domain/homebus/stores/homedb"
	"github.com/simonasgal/golabsvc/business/domain/productbus"
	"github.com/simonasgal/golabsvc/business/domain/productbus/stores/productdb"
	"github.com/simonasgal/golabsvc/business/domain/userbus"
	"github.com/simonasgal/golabsvc/business/domain/userbus/extensions/useraudit"
	"github.com/simonasgal/golabsvc/business/domain/userbus/extensions/userotel"
	"github.com/simonasgal/golabsvc/business/domain/userbus/stores/usercache"
	"github.com/simonasgal/golabsvc/business/domain/userbus/stores/userdb"
	"github.com/simonasgal/golabsvc/business/domain/vproductbus"
	"github.com/simonasgal/golabsvc/business/domain/vproductbus/stores/vproductdb"
	"github.com/simonasgal/golabsvc/business/sdk/delegate"
	"github.com/simonasgal/golabsvc/foundation/logger"
	"github.com/jmoiron/sqlx"
)

// BusDomain represents all the business domain apis needed for testing.
type BusDomain struct {
	Delegate *delegate.Delegate
	Audit    *auditbus.Business
	Home     *homebus.Business
	Product  *productbus.Business
	User     userbus.ExtBusiness
	VProduct *vproductbus.Business
}

func newBusDomains(log *logger.Logger, db *sqlx.DB) BusDomain {
	userOtelExt := userotel.NewExtension()
	userAuditExt := useraudit.NewExtension(auditbus.NewBusiness(log, auditdb.NewStore(log, db)))
	userStorage := usercache.NewStore(log, userdb.NewStore(log, db), time.Hour)

	delegate := delegate.New(log)
	auditBus := auditbus.NewBusiness(log, auditdb.NewStore(log, db))
	userBus := userbus.NewBusiness(log, delegate, userStorage, userOtelExt, userAuditExt)
	productBus := productbus.NewBusiness(log, userBus, delegate, productdb.NewStore(log, db))
	homeBus := homebus.NewBusiness(log, userBus, delegate, homedb.NewStore(log, db))
	vproductBus := vproductbus.NewBusiness(vproductdb.NewStore(log, db))

	return BusDomain{
		Delegate: delegate,
		Audit:    auditBus,
		Home:     homeBus,
		Product:  productBus,
		User:     userBus,
		VProduct: vproductBus,
	}
}
