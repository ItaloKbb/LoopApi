package usuario

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"uuid"
)

const (
	limitePadrao = 20
	limiteMaximo = 100
)

func Registrar(mux *http.ServeMux, repo *Repositorio) {
	h := &Handler{repo: repo}

	mux.HandleFunc("GET /v1/usuarios", h.listar)
	mux.HandleFunc("POST /v1/usuarios", h.criar)
	mux.HandleFunc("GET /v1/usuarios/{id}", h.buscar)
	mux.HandleFunc("PATCH /v1/usuarios/{id}", h.alterar)
	mux.HandleFunc("DELETE /v1/usuarios/{id}", h.remover)
}

type Handler struct {
	repo *Repositorio
}

type pagina struct {
	Itens  []Usuario `json:"itens"`
	Pagina int       `json:"pagina"`
	Limite int       `json:"limite"`
	Total  int       `json:"total"`
}

func (h *Handler) listar(w http.ResponseWriter, r *http.Request) {
	numero, err := lerNumero(r, "pagina", 1)
	if err != nil {
		responderErro(w, http.StatusBadRequest, err.Error())
		return
	}
	limite, err := lerNumero(r, "limite", limitePadrao)
	if err != nil {
		responderErro(w, http.StatusBadRequest, err.Error())
		return
	}
	limite = min(limite, limiteMaximo)

	usuarios, total, err := h.repo.Listar(r.Context(), numero, limite)
	if err != nil {
		slog.Error("listar usuários", "erro", err)
		responderErro(w, http.StatusInternalServerError, "erro interno")
		return
	}

	responder(w, http.StatusOK, pagina{Itens: usuarios, Pagina: numero, Limite: limite, Total: total})
}

func (h *Handler) criar(w http.ResponseWriter, r *http.Request) {
	var d Dados
	if err := json.NewDecoder(r.Body).Decode(&d); err != nil {
		responderErro(w, http.StatusBadRequest, "JSON inválido")
		return
	}

	d, err := d.Validar()
	if err != nil {
		responderErro(w, http.StatusBadRequest, err.Error())
		return
	}

	u, err := h.repo.Criar(r.Context(), d)
	if errors.Is(err, ErrEmailRepetido) {
		responderErro(w, http.StatusConflict, ErrEmailRepetido.Error())
		return
	}
	if errors.Is(err, ErrCPFCNPJRepetido) {
		responderErro(w, http.StatusConflict, ErrCPFCNPJRepetido.Error())
		return
	}
	if err != nil {
		slog.Error("criar usuário", "erro", err)
		responderErro(w, http.StatusInternalServerError, "erro interno")
		return
	}

	w.Header().Set("Location", "/v1/usuarios/"+u.ID)
	responder(w, http.StatusCreated, u)
}

func (h *Handler) buscar(w http.ResponseWriter, r *http.Request) {
	id, ok := lerID(w, r)
	if !ok {
		return
	}

	u, err := h.repo.BuscarPorID(r.Context(), id)
	if errors.Is(err, ErrNaoEncontrado) {
		responderErro(w, http.StatusNotFound, ErrNaoEncontrado.Error())
		return
	}
	if err != nil {
		slog.Error("buscar usuário", "erro", err)
		responderErro(w, http.StatusInternalServerError, "erro interno")
		return
	}

	responder(w, http.StatusOK, u)
}

func (h *Handler) alterar(w http.ResponseWriter, r *http.Request) {
	id, ok := lerID(w, r)
	if !ok {
		return
	}

	var a Alteracao
	if err := json.NewDecoder(r.Body).Decode(&a); err != nil {
		responderErro(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	a, err := a.Validar()
	if err != nil {
		responderErro(w, http.StatusBadRequest, err.Error())
		return
	}

	u, err := h.repo.Alterar(r.Context(), id, a)
	if errors.Is(err, ErrNaoEncontrado) {
		responderErro(w, http.StatusNotFound, ErrNaoEncontrado.Error())
		return
	}
	if errors.Is(err, ErrEmailRepetido) {
		responderErro(w, http.StatusConflict, ErrEmailRepetido.Error())
		return
	}
	if err != nil {
		slog.Error("alterar usuário", "erro", err)
		responderErro(w, http.StatusInternalServerError, "erro interno")
		return
	}

	responder(w, http.StatusOK, u)
}

func (h *Handler) remover(w http.ResponseWriter, r *http.Request) {
	id, ok := lerID(w, r)
	if !ok {
		return
	}

	err := h.repo.Remover(r.Context(), id)
	if errors.Is(err, ErrNaoEncontrado) {
		responderErro(w, http.StatusNotFound, ErrNaoEncontrado.Error())
		return
	}
	if err != nil {
		slog.Error("remover usuário", "erro", err)
		responderErro(w, http.StatusInternalServerError, "erro interno")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func lerID(w http.ResponseWriter, r *http.Request) (string, bool) {
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		responderErro(w, http.StatusBadRequest, "id inválido")
		return "", false
	}
	return id, true
}

func lerNumero(r *http.Request, nome string, padrao int) (int, error) {
	texto := r.URL.Query().Get(nome)
	if texto == "" {
		return padrao, nil
	}

	numero, err := strconv.Atoi(texto)
	if err != nil || numero < 1 || numero > 1_000_000 {
		return 0, fmt.Errorf("%s deve ser um número entre 1 e 1000000", nome)
	}
	return numero, nil
}

func responder(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(valor); err != nil {
		slog.Error("responder", "erro", err)
	}
}

func responderErro(w http.ResponseWriter, status int, mensagem string) {
	responder(w, status, map[string]string{"erro": mensagem})
}
