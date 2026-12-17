package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/moniq/api/internal/domain"
	"github.com/moniq/api/internal/httpx"
)

func (s *Server) loadData(w http.ResponseWriter, r *http.Request) {
	d, err := s.store.LoadData(r.Context(), userID(r))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, d)
}

func (s *Server) exportData(w http.ResponseWriter, r *http.Request) {
	d, err := s.store.LoadData(r.Context(), userID(r))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="moniq-datos-`+s.store.Today()+`.json"`)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(d)
}

func (s *Server) clearMovements(w http.ResponseWriter, r *http.Request) {
	if err := s.store.ClearMovements(r.Context(), userID(r)); err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) resetDemo(w http.ResponseWriter, r *http.Request) {
	acc, err := s.store.AccountByID(r.Context(), userID(r))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	if !acc.IsDemo {
		httpx.Error(w, r, httpx.Forbidden("Solo la cuenta de demostración puede restaurar los datos demo."))
		return
	}
	if err := s.store.ResetDemo(r.Context(), acc.ID); err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) getSettings(w http.ResponseWriter, r *http.Request) {
	st, err := s.store.GetSettings(r.Context(), userID(r))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, st)
}

func (s *Server) putSettings(w http.ResponseWriter, r *http.Request) {
	var in domain.Settings
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.Error(w, r, err)
		return
	}
	if err := domain.ValidateSettings(in); err != nil {
		httpx.Error(w, r, err)
		return
	}
	st, err := s.store.SaveSettings(r.Context(), userID(r), in)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, st)
}

// ---- categorías ----

func (s *Server) createCategory(w http.ResponseWriter, r *http.Request) {
	var in domain.CategoryInput
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.Error(w, r, err)
		return
	}
	if err := domain.ValidateCategoryInput(in); err != nil {
		httpx.Error(w, r, err)
		return
	}
	c, err := s.store.CreateCategory(r.Context(), userID(r), in)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, c)
}

func (s *Server) updateCategory(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(w, r, "La categoría no existe.")
	if !ok {
		return
	}
	var in domain.CategoryPatch
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.Error(w, r, err)
		return
	}
	if err := domain.ValidateCategoryPatch(in); err != nil {
		httpx.Error(w, r, err)
		return
	}
	c, err := s.store.UpdateCategory(r.Context(), userID(r), id, in)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, c)
}

func (s *Server) deleteCategory(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(w, r, "La categoría no existe.")
	if !ok {
		return
	}
	var in domain.DeleteCategoryInput
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.Error(w, r, err)
		return
	}
	if err := s.store.DeleteCategory(r.Context(), userID(r), id, in); err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.NoContent(w)
}

// ---- conceptos ----

func (s *Server) createConcept(w http.ResponseWriter, r *http.Request) {
	var in domain.ConceptInput
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.Error(w, r, err)
		return
	}
	if err := domain.ValidateConceptInput(in); err != nil {
		httpx.Error(w, r, err)
		return
	}
	c, err := s.store.CreateConcept(r.Context(), userID(r), in)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, c)
}

func (s *Server) updateConcept(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(w, r, "El concepto no existe.")
	if !ok {
		return
	}
	var in domain.ConceptPatch
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.Error(w, r, err)
		return
	}
	if err := domain.ValidateConceptPatch(in); err != nil {
		httpx.Error(w, r, err)
		return
	}
	c, err := s.store.UpdateConcept(r.Context(), userID(r), id, in)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, c)
}

func (s *Server) deleteConcept(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(w, r, "El concepto no existe.")
	if !ok {
		return
	}
	if err := s.store.DeleteConcept(r.Context(), userID(r), id); err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.NoContent(w)
}

// ---- movimientos ----

func (s *Server) createTransaction(w http.ResponseWriter, r *http.Request) {
	var in domain.TransactionInput
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.Error(w, r, err)
		return
	}
	if err := domain.ValidateTransactionInput(in, domain.TodayIn(s.cfg.Timezone, time.Now())); err != nil {
		httpx.Error(w, r, err)
		return
	}
	t, err := s.store.CreateTransaction(r.Context(), userID(r), in)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, t)
}

func (s *Server) updateTransaction(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(w, r, "El movimiento no existe.")
	if !ok {
		return
	}
	var in domain.TransactionInput
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.Error(w, r, err)
		return
	}
	if err := domain.ValidateTransactionInput(in, domain.TodayIn(s.cfg.Timezone, time.Now())); err != nil {
		httpx.Error(w, r, err)
		return
	}
	t, err := s.store.UpdateTransaction(r.Context(), userID(r), id, in)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, t)
}

func (s *Server) removeTransaction(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(w, r, "El movimiento no existe.")
	if !ok {
		return
	}
	if err := s.store.RemoveTransaction(r.Context(), userID(r), id); err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) restoreTransaction(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(w, r, "El movimiento no existe.")
	if !ok {
		return
	}
	if err := s.store.RestoreTransaction(r.Context(), userID(r), id); err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.NoContent(w)
}

// ---- presupuestos ----

func (s *Server) createBudget(w http.ResponseWriter, r *http.Request) {
	var in struct {
		CategoryID string  `json:"categoryId"`
		Limit      float64 `json:"limit"`
	}
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.Error(w, r, err)
		return
	}
	if !domain.IsUUID(in.CategoryID) {
		httpx.Error(w, r, httpx.Invalid("Elige una categoría de egresos.", "categoryId"))
		return
	}
	if err := domain.ValidateBudgetLimit(in.Limit); err != nil {
		httpx.Error(w, r, err)
		return
	}
	b, err := s.store.CreateBudget(r.Context(), userID(r), in.CategoryID, in.Limit)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, b)
}

func (s *Server) updateBudget(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(w, r, "El presupuesto no existe.")
	if !ok {
		return
	}
	var in struct {
		Limit float64 `json:"limit"`
	}
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.Error(w, r, err)
		return
	}
	if err := domain.ValidateBudgetLimit(in.Limit); err != nil {
		httpx.Error(w, r, err)
		return
	}
	b, err := s.store.UpdateBudget(r.Context(), userID(r), id, in.Limit)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, b)
}

func (s *Server) removeBudget(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(w, r, "El presupuesto no existe.")
	if !ok {
		return
	}
	if err := s.store.RemoveBudget(r.Context(), userID(r), id); err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.NoContent(w)
}
