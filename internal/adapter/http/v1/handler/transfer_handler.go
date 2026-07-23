package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/XoDeR/digital-wallet-go/internal/adapter/http/v1/dto"
	"github.com/XoDeR/digital-wallet-go/internal/domain/entity"
	"github.com/XoDeR/digital-wallet-go/internal/infrastructure/hmacutil"
	"github.com/XoDeR/digital-wallet-go/internal/usecase"
	"github.com/XoDeR/digital-wallet-go/pkg/response"
	"github.com/XoDeR/digital-wallet-go/pkg/uuidv7"
	"github.com/gin-gonic/gin"
)

type TransferHandler struct {
	transfers *usecase.TransferUseCase
	limits    *usecase.RateLimitUseCase
}

func NewTransferHandler(transfers *usecase.TransferUseCase, limits *usecase.RateLimitUseCase) *TransferHandler {
	return &TransferHandler{transfers: transfers, limits: limits}
}

func (h *TransferHandler) Create(c *gin.Context) {
	var req dto.TransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request", err)
		return
	}
	userID, err := currentUserID(c)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "unauthorized", err)
		return
	}
	if h.limits != nil {
		if err := h.limits.CheckTransfer(c.Request.Context(), userID, req.AmountMinor); err != nil {
			mapAdminError(c, err)
			return
		}
	}
	fromID, err := uuidv7.Parse(req.FromWalletID)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid from_wallet_id", err)
		return
	}
	toID, err := uuidv7.Parse(req.ToWalletID)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid to_wallet_id", err)
		return
	}
	result, err := h.transfers.Transfer(c.Request.Context(), userID, fromID, toID, req.AmountMinor, req.Description)
	if err != nil {
		mapMoneyError(c, err)
		return
	}
	response.Success(c, http.StatusCreated, toTxnResponse(result.Transaction))
}

type WebhookHandler struct {
	payments   *usecase.PaymentWebhookUseCase
	hmacSecret string
	limits     *usecase.RateLimitUseCase
}

func NewWebhookHandler(payments *usecase.PaymentWebhookUseCase, hmacSecret string, limits *usecase.RateLimitUseCase) *WebhookHandler {
	return &WebhookHandler{payments: payments, hmacSecret: hmacSecret, limits: limits}
}

func (h *WebhookHandler) Payments(c *gin.Context) {
	if h.limits != nil {
		if err := h.limits.CheckWebhookIP(c.Request.Context(), c.ClientIP()); err != nil {
			response.Error(c, http.StatusTooManyRequests, "rate limited", err)
			return
		}
	}
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid body", err)
		return
	}
	sig := c.GetHeader("X-Signature")
	if !hmacutil.Verify(h.hmacSecret, body, sig) {
		response.Error(c, http.StatusUnauthorized, "invalid signature", nil)
		return
	}
	var req dto.PaymentWebhookRequest
	if err := json.Unmarshal(body, &req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid json", err)
		return
	}
	walletID, err := uuidv7.Parse(req.WalletID)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid wallet_id", err)
		return
	}
	txn, err := h.payments.Handle(c.Request.Context(), usecase.PaymentWebhookInput{
		EventID: req.EventID, Type: req.Type, WalletID: walletID,
		AmountMinor: req.AmountMinor, Currency: req.Currency, RawPayload: body,
	})
	if err != nil {
		if errors.Is(err, entity.ErrConflict) {
			response.SuccessMessage(c, http.StatusOK, "already processed", nil)
			return
		}
		mapMoneyError(c, err)
		return
	}
	response.Success(c, http.StatusOK, toTxnResponse(txn))
}

type FxHandler struct {
	fx *usecase.FxUseCase
}

func NewFxHandler(fx *usecase.FxUseCase) *FxHandler {
	return &FxHandler{fx: fx}
}

func (h *FxHandler) List(c *gin.Context) {
	rates, err := h.fx.List(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed to list rates", err)
		return
	}
	response.Success(c, http.StatusOK, rates)
}

func (h *FxHandler) Upsert(c *gin.Context) {
	var req dto.UpsertFxRateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request", err)
		return
	}
	if err := h.fx.Upsert(c.Request.Context(), req.FromCCY, req.ToCCY, req.Rate); err != nil {
		response.Error(c, http.StatusBadRequest, "failed to upsert rate", err)
		return
	}
	response.SuccessMessage(c, http.StatusOK, "rate updated", nil)
}

func mapMoneyError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, entity.ErrInsufficientFunds):
		response.Error(c, http.StatusUnprocessableEntity, "insufficient funds", err)
	case errors.Is(err, entity.ErrNotFound):
		response.Error(c, http.StatusNotFound, "not found", err)
	case errors.Is(err, entity.ErrForbidden):
		response.Error(c, http.StatusForbidden, "forbidden", err)
	case errors.Is(err, entity.ErrWalletFrozen), errors.Is(err, entity.ErrCurrencyMismatch):
		response.Error(c, http.StatusConflict, "conflict", err)
	default:
		response.Error(c, http.StatusBadRequest, "request failed", err)
	}
}

func toTxnResponse(txn *entity.LedgerTransaction) dto.TransactionResponse {
	resp := dto.TransactionResponse{
		ID: stringID(txn.ID), Type: string(txn.TxnType), Description: txn.Description,
		SrcCurrency: txn.SrcCurrency, DstCurrency: txn.DstCurrency,
		SrcAmountMinor: txn.SrcAmountMinor, DstAmountMinor: txn.DstAmountMinor,
		CreatedAt: txn.CreatedAt.UTC().Format(time.RFC3339),
	}
	if txn.FxRate != nil {
		resp.FxRate = txn.FxRate
	}
	return resp
}

func stringID(id uuidv7.UUID) string { return id.String() }
