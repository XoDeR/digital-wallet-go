package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/XoDeR/digital-wallet-go/internal/adapter/http/v1/dto"
	"github.com/XoDeR/digital-wallet-go/internal/adapter/pdf"
	"github.com/XoDeR/digital-wallet-go/internal/domain/entity"
	"github.com/XoDeR/digital-wallet-go/internal/usecase"
	"github.com/XoDeR/digital-wallet-go/pkg/response"
	"github.com/XoDeR/digital-wallet-go/pkg/uuidv7"
	"github.com/gin-gonic/gin"
)

type AdminHandler struct {
	admin *usecase.AdminUseCase
}

func NewAdminHandler(admin *usecase.AdminUseCase) *AdminHandler {
	return &AdminHandler{admin: admin}
}

func (h *AdminHandler) Refund(c *gin.Context) {
	var req dto.RefundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request", err)
		return
	}
	adminID, err := currentUserID(c)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "unauthorized", err)
		return
	}
	txnID, err := uuidv7.Parse(req.TransactionID)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid transaction_id", err)
		return
	}
	txn, err := h.admin.Refund(c.Request.Context(), adminID, txnID, req.Reason)
	if err != nil {
		mapMoneyError(c, err)
		return
	}
	response.Success(c, http.StatusCreated, toTxnResponse(txn))
}

func (h *AdminHandler) Freeze(c *gin.Context) {
	id, err := uuidv7.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid wallet id", err)
		return
	}
	if err := h.admin.FreezeWallet(c.Request.Context(), id, true); err != nil {
		mapWalletError(c, err)
		return
	}
	response.SuccessMessage(c, http.StatusOK, "wallet frozen", nil)
}

func (h *AdminHandler) Unfreeze(c *gin.Context) {
	id, err := uuidv7.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid wallet id", err)
		return
	}
	if err := h.admin.FreezeWallet(c.Request.Context(), id, false); err != nil {
		mapWalletError(c, err)
		return
	}
	response.SuccessMessage(c, http.StatusOK, "wallet unfrozen", nil)
}

func (h *AdminHandler) RunRecon(c *gin.Context) {
	run, err := h.admin.RunReconciliation(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "reconciliation failed", err)
		return
	}
	response.Success(c, http.StatusOK, toReconResponse(run))
}

func (h *AdminHandler) ListRecon(c *gin.Context) {
	page := response.GetPageFromQuery(c)
	pageSize := response.GetPageSizeFromQuery(c)
	runs, total, err := h.admin.ListReconRuns(c.Request.Context(), page, pageSize)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed to list runs", err)
		return
	}
	items := make([]dto.ReconRunResponse, 0, len(runs))
	for i := range runs {
		items = append(items, toReconResponse(&runs[i]))
	}
	response.SuccessWithPagination(c, http.StatusOK, items, total, page, pageSize)
}

type SupportHandler struct {
	support *usecase.SupportUseCase
}

func NewSupportHandler(support *usecase.SupportUseCase) *SupportHandler {
	return &SupportHandler{support: support}
}

func (h *SupportHandler) ListUsers(c *gin.Context) {
	page := response.GetPageFromQuery(c)
	pageSize := response.GetPageSizeFromQuery(c)
	users, total, err := h.support.ListUsers(c.Request.Context(), page, pageSize)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed to list users", err)
		return
	}
	items := make([]dto.UserResponse, 0, len(users))
	for _, u := range users {
		items = append(items, dto.UserResponse{
			ID: u.ID.String(), Email: u.Email, Role: string(u.Role),
			Status: string(u.Status), CreatedAt: u.CreatedAt.UTC().Format(time.RFC3339),
		})
	}
	response.SuccessWithPagination(c, http.StatusOK, items, total, page, pageSize)
}

func (h *SupportHandler) GetUser(c *gin.Context) {
	id, err := uuidv7.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid user id", err)
		return
	}
	u, err := h.support.GetUser(c.Request.Context(), id)
	if err != nil {
		mapWalletError(c, err)
		return
	}
	response.Success(c, http.StatusOK, dto.UserResponse{
		ID: u.ID.String(), Email: u.Email, Role: string(u.Role),
		Status: string(u.Status), CreatedAt: u.CreatedAt.UTC().Format(time.RFC3339),
	})
}

func (h *SupportHandler) ListUserWallets(c *gin.Context) {
	id, err := uuidv7.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid user id", err)
		return
	}
	views, err := h.support.ListUserWallets(c.Request.Context(), id)
	if err != nil {
		mapWalletError(c, err)
		return
	}
	out := make([]dto.WalletResponse, 0, len(views))
	for i := range views {
		out = append(out, toWalletResponse(&views[i]))
	}
	response.Success(c, http.StatusOK, out)
}

func (h *SupportHandler) GetWallet(c *gin.Context) {
	id, err := uuidv7.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid wallet id", err)
		return
	}
	view, err := h.support.GetWallet(c.Request.Context(), id)
	if err != nil {
		mapWalletError(c, err)
		return
	}
	response.Success(c, http.StatusOK, toWalletResponse(view))
}

func (h *SupportHandler) ListWalletTxns(c *gin.Context) {
	id, err := uuidv7.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid wallet id", err)
		return
	}
	page := response.GetPageFromQuery(c)
	pageSize := response.GetPageSizeFromQuery(c)
	entries, total, err := h.support.ListWalletTransactions(c.Request.Context(), id, page, pageSize)
	if err != nil {
		mapWalletError(c, err)
		return
	}
	items := make([]dto.LedgerEntryResponse, 0, len(entries))
	for _, e := range entries {
		items = append(items, dto.LedgerEntryResponse{
			ID: e.ID.String(), TransactionID: e.TransactionID.String(),
			Direction: string(e.Direction), AmountMinor: e.AmountMinor,
			Currency: e.Currency, CreatedAt: e.CreatedAt.UTC().Format(time.RFC3339),
		})
	}
	response.SuccessWithPagination(c, http.StatusOK, items, total, page, pageSize)
}

func (h *SupportHandler) GetTransaction(c *gin.Context) {
	id, err := uuidv7.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid transaction id", err)
		return
	}
	txn, err := h.support.GetTransaction(c.Request.Context(), id)
	if err != nil {
		mapWalletError(c, err)
		return
	}
	entries := make([]dto.LedgerEntryResponse, 0, len(txn.Entries))
	for _, e := range txn.Entries {
		entries = append(entries, dto.LedgerEntryResponse{
			ID: e.ID.String(), TransactionID: e.TransactionID.String(),
			Direction: string(e.Direction), AmountMinor: e.AmountMinor,
			Currency: e.Currency, CreatedAt: e.CreatedAt.UTC().Format(time.RFC3339),
		})
	}
	resp := toTxnResponse(txn)
	response.Success(c, http.StatusOK, gin.H{"transaction": resp, "entries": entries})
}

func (h *SupportHandler) ListWebhooks(c *gin.Context) {
	page := response.GetPageFromQuery(c)
	pageSize := response.GetPageSizeFromQuery(c)
	eventID := c.Query("event_id")
	items, total, err := h.support.ListWebhooks(c.Request.Context(), eventID, page, pageSize)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed to list webhooks", err)
		return
	}
	out := make([]dto.WebhookEventResponse, 0, len(items))
	for _, w := range items {
		out = append(out, dto.WebhookEventResponse{
			ID: w.ID.String(), EventID: w.EventID,
			Payload: json.RawMessage(w.Payload),
			ProcessedAt: w.ProcessedAt.UTC().Format(time.RFC3339),
		})
	}
	response.SuccessWithPagination(c, http.StatusOK, out, total, page, pageSize)
}

func (h *SupportHandler) ListSuspicious(c *gin.Context) {
	page := response.GetPageFromQuery(c)
	pageSize := response.GetPageSizeFromQuery(c)
	items, total, err := h.support.ListSuspicious(c.Request.Context(), page, pageSize)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed to list events", err)
		return
	}
	out := make([]dto.SuspiciousEventResponse, 0, len(items))
	for _, e := range items {
		out = append(out, dto.SuspiciousEventResponse{
			ID: e.ID.String(), ActorKey: e.ActorKey, Action: e.Action,
			Reason: e.Reason, CreatedAt: e.CreatedAt.UTC().Format(time.RFC3339),
		})
	}
	response.SuccessWithPagination(c, http.StatusOK, out, total, page, pageSize)
}

func (h *SupportHandler) ListRecon(c *gin.Context) {
	page := response.GetPageFromQuery(c)
	pageSize := response.GetPageSizeFromQuery(c)
	runs, total, err := h.support.ListReconRuns(c.Request.Context(), page, pageSize)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed to list runs", err)
		return
	}
	items := make([]dto.ReconRunResponse, 0, len(runs))
	for i := range runs {
		items = append(items, toReconResponse(&runs[i]))
	}
	response.SuccessWithPagination(c, http.StatusOK, items, total, page, pageSize)
}

type StatementHandler struct {
	statements *usecase.StatementUseCase
}

func NewStatementHandler(statements *usecase.StatementUseCase) *StatementHandler {
	return &StatementHandler{statements: statements}
}

func (h *StatementHandler) Download(c *gin.Context) {
	ownerID, err := currentUserID(c)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "unauthorized", err)
		return
	}
	walletID, err := uuidv7.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid wallet id", err)
		return
	}
	fromStr := c.DefaultQuery("from", time.Now().UTC().AddDate(0, -1, 0).Format("2006-01-02"))
	toStr := c.DefaultQuery("to", time.Now().UTC().AddDate(0, 0, 1).Format("2006-01-02"))
	from, err := time.Parse("2006-01-02", fromStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid from date", err)
		return
	}
	to, err := time.Parse("2006-01-02", toStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid to date", err)
		return
	}
	data, err := h.statements.Build(c.Request.Context(), ownerID, walletID, from.UTC(), to.UTC(), false)
	if err != nil {
		mapWalletError(c, err)
		return
	}
	bytes, err := pdf.RenderStatement(data)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "pdf render failed", err)
		return
	}
	c.Header("Content-Disposition", "attachment; filename=statement.pdf")
	c.Data(http.StatusOK, "application/pdf", bytes)
}

func toReconResponse(run *entity.ReconciliationRun) dto.ReconRunResponse {
	return dto.ReconRunResponse{
		ID: run.ID.String(), Status: string(run.Status),
		DebitTotal: run.DebitTotal, CreditTotal: run.CreditTotal, Imbalance: run.Imbalance,
		Notes: run.Notes, Details: json.RawMessage(run.Details),
		StartedAt: run.StartedAt.UTC().Format(time.RFC3339),
		FinishedAt: run.FinishedAt.UTC().Format(time.RFC3339),
	}
}

func mapAdminError(c *gin.Context, err error) {
	if errors.Is(err, usecase.ErrRateLimited) {
		response.Error(c, http.StatusTooManyRequests, "rate limited", err)
		return
	}
	mapMoneyError(c, err)
}
