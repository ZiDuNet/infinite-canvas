package handler

import (
	"net/http"

	"github.com/tigerowo/infinite-canvas/service"
)

// AdminAdoptPrompt 把同步项复制成手动内容，封面转存到对象存储。
func AdminAdoptPrompt(w http.ResponseWriter, r *http.Request, id string) {
	saved, err := service.AdoptPrompt(id)
	if err != nil {
		FailError(w, err)
		return
	}
	OK(w, saved)
}
