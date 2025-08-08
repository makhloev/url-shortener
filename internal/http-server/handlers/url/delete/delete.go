package delete

import (
	"net/http"
	"url-shortener/internal/lib/logger/sl"
	"url-shortener/internal/storage"

	"github.com/go-chi/chi/v5"
	"golang.org/x/exp/slog"
)

func New(log *slog.Logger, storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		alias := chi.URLParam(r, "alias")
		if alias == "" {
			http.Error(w, "alias is required", http.StatusBadRequest)
			return
		}

		err := storage.Delete(alias)
		if err != nil {
			log.Error("failed to delete url", sl.Err(err))
			http.Error(w, "failed to delete url", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent) // 204 No Content
	}
}
