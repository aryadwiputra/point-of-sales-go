package units

import (
	"context"
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

// UnitForm is the unit create/edit form.
type UnitForm struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	Symbol string `json:"symbol"`
}

func (f *UnitForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(10)),
		rule.Field(&f.Name, rule.Required, rule.Max(50)),
		rule.Field(&f.Symbol, rule.Required, rule.Max(10)),
	)
}

// Index lists every unit ordered by name; units are global, not tenant-scoped.
func Index(r *web.Request) *web.Response {
	units, err := model.Query[models.Unit]().
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Units/Index", inertia.Props{"units": units})
}

// codeTaken checks a unit code against all units, the unit itself excluded
// when ignore is non-zero.
func codeTaken(ctx context.Context, code string, ignore int64) (bool, error) {
	query := model.Query[models.Unit]().WhereEq("code", code)
	if ignore != 0 {
		query = query.WhereNe("id", ignore)
	}

	return query.Exists(ctx)
}

// Store creates a unit.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[UnitForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageUnits()); err != nil {
		return web.Fail(err)
	}

	taken, err := codeTaken(r, form.Code, 0)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Fail(fmt.Errorf("kode satuan %s sudah dipakai", form.Code))
	}

	unit := models.Unit{
		Code:   form.Code,
		Name:   form.Name,
		Symbol: form.Symbol,
	}
	if err := model.Create(r, &unit); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("success", "Satuan berhasil ditambahkan.")
}

// Update changes a unit's code, name, or symbol.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UnitForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageUnits()); err != nil {
		return web.Fail(err)
	}

	unit, err := model.FromRoute[models.Unit](r, "unit")
	if err != nil {
		return web.Fail(err)
	}

	taken, err := codeTaken(r, form.Code, unit.ID)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Fail(fmt.Errorf("kode satuan %s sudah dipakai", form.Code))
	}

	unit.Code = form.Code
	unit.Name = form.Name
	unit.Symbol = form.Symbol
	if err := model.Save(r, &unit); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("success", "Satuan berhasil diperbarui.")
}

// Destroy deletes a unit unless product pivots still reference it.
func Destroy(r *web.Request) *web.Response {
	unit, err := model.FromRoute[models.Unit](r, "unit")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageUnits()); err != nil {
		return web.Fail(err)
	}

	inUse, err := model.Query[models.ProductUnit]().
		WhereEq("unit_id", unit.ID).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if inUse {
		return web.Back().With("error", "Satuan masih dipakai produk. Lepaskan dari produk terlebih dahulu.")
	}

	if err := model.Delete(r, &unit); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("success", "Satuan berhasil dihapus.")
}
