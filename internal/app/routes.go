package app

import (
	"github.com/gorilla/mux"
	"github.com/klokku/klokku/internal/config"
	httpSwagger "github.com/swaggo/http-swagger"

	_ "github.com/klokku/klokku/docs" // Import generated docs
)

// RegisterRoutes registers all API endpoints.
func RegisterRoutes(r *mux.Router, deps *Dependencies, cfg config.Application) {

	// Swagger UI
	r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	// Budget Plan
	r.HandleFunc("/api/budgetplan", deps.BudgetPlanHandler.ListPlans).Methods("GET")
	r.HandleFunc("/api/budgetplan", deps.BudgetPlanHandler.CreatePlan).Methods("POST")
	r.HandleFunc("/api/budgetplan/{planId}", deps.BudgetPlanHandler.GetPlan).Methods("GET")
	r.HandleFunc("/api/budgetplan/{planId}", deps.BudgetPlanHandler.UpdatePlan).Methods("PUT")
	r.HandleFunc("/api/budgetplan/{planId}", deps.BudgetPlanHandler.DeletePlan).Methods("DELETE")
	r.HandleFunc("/api/budgetplan/{planId}/duplicate", deps.BudgetPlanHandler.DuplicatePlan).Methods("POST")

	// Budget Item
	r.HandleFunc("/api/budgetplan/{planId}/item", deps.BudgetPlanHandler.RegisterItem).Methods("POST")
	r.HandleFunc("/api/budgetplan/{planId}/item/{itemId}", deps.BudgetPlanHandler.UpdateItem).Methods("PUT")
	r.HandleFunc("/api/budgetplan/{planId}/item/{itemId}/position", deps.BudgetPlanHandler.SetItemPosition).Methods("PUT")
	r.HandleFunc("/api/budgetplan/{planId}/item/{itemId}", deps.BudgetPlanHandler.DeleteItem).Methods("DELETE")

	// Budget Plan Report
	r.HandleFunc("/api/budgetplan/{planId}/report", deps.BudgetPlanReportHandler.GetReport).Methods("GET")
	r.HandleFunc("/api/budgetplan/{planId}/report/item/{itemId}", deps.BudgetPlanReportHandler.GetItemReport).Methods("GET")

	// Webhook management (authenticated)
	r.HandleFunc("/api/webhook", deps.WebhookHandler.CreateWebhook).Methods("POST")
	r.HandleFunc("/api/webhook", deps.WebhookHandler.ListWebhooks).Methods("GET")
	r.HandleFunc("/api/webhook/{id}", deps.WebhookHandler.DeleteWebhook).Methods("DELETE")

	// Webhook execution (no authentication required)
	r.HandleFunc("/api/webhook/{token}", deps.WebhookHandler.HandleWebhook).Methods("POST")

	// Weekly Plan item
	r.HandleFunc("/api/weeklyplan", deps.WeeklyPlanHandler.GetPlan).Queries("date", "{date}").Methods("GET")
	r.HandleFunc("/api/weeklyplan", deps.WeeklyPlanHandler.ResetWeek).Queries("date", "{date}").Methods("DELETE")
	r.HandleFunc("/api/weeklyplan/item", deps.WeeklyPlanHandler.UpdateItem).Queries("date", "{date}").Methods("PUT")
	r.HandleFunc("/api/weeklyplan/item/{itemId}", deps.WeeklyPlanHandler.ResetItem).Methods("DELETE")
	r.HandleFunc("/api/weeklyplan/off-week", deps.WeeklyPlanHandler.SetOffWeek).Queries("date", "{date}").Methods("PUT")

	// Events
	r.HandleFunc("/api/event", deps.CurrentEventHandler.StartEvent).Methods("POST")
	r.HandleFunc("/api/event/current/start", deps.CurrentEventHandler.ModifyCurrentEventStartTime).Methods("PATCH", "PUT")
	r.HandleFunc("/api/event/current/notes", deps.CurrentEventHandler.ModifyCurrentEventNotes).Methods("PATCH")
	r.HandleFunc("/api/event/current", deps.CurrentEventHandler.GetCurrentEvent).Methods("GET")

	// Stats
	r.HandleFunc("/api/stats/weekly", deps.StatsHandler.GetWeeklyStats).Queries("date", "{date}").Methods("GET")
	r.HandleFunc("/api/stats/item-history", deps.StatsHandler.GetPlanItemByWeekHistoryStats).
		Methods("GET").
		Queries("from", "{from}", "to", "{to}", "budgetItemId", "{budgetItemId}")

	// User management
	r.HandleFunc("/api/user/current/dashboard", deps.DashboardHandler.GetConfiguration).Methods("GET")
	r.HandleFunc("/api/user/current/dashboard", deps.DashboardHandler.SaveConfiguration).Methods("PUT")
	r.HandleFunc("/api/user/current/dashboard", deps.DashboardHandler.ResetConfiguration).Methods("DELETE")
	r.HandleFunc("/api/user/current", deps.UserHandler.CurrentUser).Methods("GET")
	r.HandleFunc("/api/user/current", deps.UserHandler.UpdateUser).Methods("PUT")
	r.HandleFunc("/api/user/current/photo", deps.UserHandler.UploadPhoto).Methods("PUT")
	r.HandleFunc("/api/user/current/photo", deps.UserHandler.GetPhoto).Methods("GET")
	r.HandleFunc("/api/user/current/photo", deps.UserHandler.DeletePhoto).Methods("DELETE")
	r.HandleFunc("/api/user", deps.UserHandler.CreateUser).Methods("POST")
	r.HandleFunc("/api/user/name-availability", deps.UserHandler.IsUsernameAvailable).Methods("GET").Queries("username", "{username}")
	r.HandleFunc("/api/user", deps.UserHandler.GetAvailableUsers).Methods("GET")
	r.HandleFunc("/api/user/{userUid}", deps.UserHandler.DeleteUser).Methods("DELETE")
	r.HandleFunc("/api/user/{userUid}/photo", deps.UserHandler.GetPhoto).Methods("GET")

	// Klokku Calendar
	r.HandleFunc("/api/calendar/event", deps.KlokkuCalendarHandler.GetEvents).Queries("from", "{from}", "to", "{to}").Methods("GET")
	r.HandleFunc("/api/calendar/event", deps.KlokkuCalendarHandler.CreateEvent).Methods("POST")
	r.HandleFunc("/api/calendar/event/recent", deps.KlokkuCalendarHandler.GetLastEvents).Methods("GET").Queries("last", "{last}")
	r.HandleFunc("/api/calendar/event/{eventUid}", deps.KlokkuCalendarHandler.UpdateEvent).Methods("PUT")
	r.HandleFunc("/api/calendar/event/{eventUid}", deps.KlokkuCalendarHandler.PatchEvent).Methods("PATCH")
	r.HandleFunc("/api/calendar/event/{eventUid}", deps.KlokkuCalendarHandler.DeleteEvent).Methods("DELETE")

	// ClickUp integration
	r.HandleFunc("/api/integrations/clickup/auth/login", deps.ClickUpAuth.OAuthLogin).Methods("GET")
	r.HandleFunc("/api/integrations/clickup/auth/callback", deps.ClickUpAuth.OAuthCallback).Methods("GET")
	r.HandleFunc("/api/integrations/clickup/auth", deps.ClickUpAuth.IsAuthenticated).Methods("GET")
	r.HandleFunc("/api/integrations/clickup/auth", deps.ClickUpHandler.DisableIntegration).Methods("DELETE")
	r.HandleFunc("/api/integrations/clickup/workspace", deps.ClickUpHandler.ListWorkspaces).Methods("GET")
	r.HandleFunc("/api/integrations/clickup/space", deps.ClickUpHandler.ListSpaces).Queries("workspaceId", "{workspaceId}").Methods("GET")
	r.HandleFunc("/api/integrations/clickup/tag", deps.ClickUpHandler.ListTags).Queries("spaceId", "{spaceId}").Methods("GET")
	r.HandleFunc("/api/integrations/clickup/folder", deps.ClickUpHandler.ListFolders).Queries("spaceId", "{spaceId}").Methods("GET")
	r.HandleFunc("/api/integrations/clickup/configuration/{budgetPlanId}", deps.ClickUpHandler.GetConfiguration).Methods("GET")
	r.HandleFunc("/api/integrations/clickup/configuration/{budgetPlanId}", deps.ClickUpHandler.StoreConfiguration).Methods("PUT")
	r.HandleFunc("/api/integrations/clickup/configuration/{budgetPlanId}", deps.ClickUpHandler.DeleteBudgetPlanConfiguration).Methods("DELETE")
	r.HandleFunc("/api/integrations/clickup/tasks", deps.ClickUpHandler.GetTasks).Queries("budgetItemId", "{budgetItemId}").Methods("GET")
}
