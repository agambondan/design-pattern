package accounting

func (r *Repository) MigrateExtra() error {
	return r.db.AutoMigrate(&periodLockModel{}, &invoiceModel{}, &billModel{}, &paymentModel{})
}
