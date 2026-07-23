package handler

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/XoDeR/digital-wallet-go/internal/adapter/http/v1/dto"
	"github.com/XoDeR/digital-wallet-go/internal/adapter/http/v1/middleware"
	"github.com/XoDeR/digital-wallet-go/internal/domain/entity"
	"github.com/XoDeR/digital-wallet-go/internal/usecase"
	"github.com/XoDeR/digital-wallet-go/pkg/response"
	"github.com/XoDeR/digital-wallet-go/pkg/uuidv7"
	"github.com/gin-gonic/gin"
)

type WalletHandler struct {
	wallets *usecase.WalletUseCase
}

func NewWalletHandler(wallets *usecase.WalletUseCase) *WalletHandler {
	return &WalletHandler{wallets: wallets}
}

func (h *WalletHandler) Create(c *gin.Context) {
	var req dto.CreateWalletRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request", err)
		return
	}
	ownerID, err := currentUserID(c)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "unauthorized", err)
		return
	}
	view, err := h.wallets.Create(c.Request.Context(), ownerID, strings.ToUpper(req.Currency))
	if err != nil {
		mapWalletError(c, err)
		return
	}
	response.Success(c, http.StatusCreated, toWalletResponse(view))
}

func (h *WalletHandler) List(c *gin.Context) {
	ownerID, err := currentUserID(c)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "unauthorized", err)
		return
	}
	views, err := h.wallets.List(c.Request.Context(), ownerID)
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

func (h *WalletHandler) Get(c *gin.Context) {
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
	view, err := h.wallets.Get(c.Request.Context(), ownerID, walletID, false)
	if err != nil {
		mapWalletError(c, err)
		return
	}
	response.Success(c, http.StatusOK, toWalletResponse(view))
}

func (h *WalletHandler) ListTransactions(c *gin.Context) {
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
	page := response.GetPageFromQuery(c)
	pageSize := response.GetPageSizeFromQuery(c)
	entries, total, err := h.wallets.ListTransactions(c.Request.Context(), ownerID, walletID, page, pageSize, false)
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

func currentUserID(c *gin.Context) (uuidv7.UUID, error) {
	raw, ok := c.Get(middleware.ContextUserIDKey)
	if !ok {
		return uuidv7.Nil, entity.ErrUnauthorized
	}
	s, _ := raw.(string)
	return uuidv7.Parse(s)
}

func toWalletResponse(view *usecase.WalletView) dto.WalletResponse {
	return dto.WalletResponse{
		ID: view.Wallet.ID.String(), OwnerUserID: view.Wallet.OwnerUserID.String(),
		Currency: view.Wallet.Currency, Status: string(view.Wallet.Status),
		Balance: view.Balance, CreatedAt: view.Wallet.CreatedAt.UTC().Format(time.RFC3339),
	}
}

func mapWalletError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, entity.ErrNotFound):
		response.Error(c, http.StatusNotFound, "not found", err)
	case errors.Is(err, entity.ErrForbidden):
		response.Error(c, http.StatusForbidden, "forbidden", err)
	case errors.Is(err, entity.ErrUnauthorized):
		response.Error(c, http.StatusUnauthorized, "unauthorized", err)
	default:
		response.Error(c, http.StatusBadRequest, "request failed", err)
	}
}
