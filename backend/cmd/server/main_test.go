// Test registrasi route: memastikan semua endpoint terdaftar
// tanpa butuh koneksi database (setupApp dengan db=nil).
package main

import (
	"testing"

	"cmms-go/internal/config"
)

func TestRoutesRegistered(t *testing.T) {
	cfg := config.Load()
	app := setupApp(cfg, nil)

	// path yang wajib ada (method + path)
	required := []string{
		"GET /health",
		"POST /auth/signin",
		"POST /auth/refresh",
		"POST /auth/logout",
		"GET /auth/me",
		"POST /work-orders/search",
		"GET /work-orders/:id",
		"POST /work-orders/",
		"PATCH /work-orders/:id",
		"DELETE /work-orders/:id",
		"POST /assets/search",
		"GET /assets/:id",
		"POST /assets/",
		"GET /locations/:id",
		"POST /locations/",
		"POST /parts/search",
		"GET /parts/:id",
		"POST /parts/",
		"POST /parts/:id/restock",
		"POST /purchase-orders/search",
		"GET /purchase-orders/:id",
		"POST /purchase-orders/",
		"PATCH /purchase-orders/:id/respond",
		"POST /public-requests/search",
		"GET /public-requests/:id",
		"PATCH /public-requests/:id",
		"GET /public-requests/:id/history",
		"POST /public/requests/",
		"GET /public/requests/:uuid",
		"POST /public/requests/:uuid/cancel",
		"GET /checklists/",
		"GET /checklists/:id",
		"POST /checklists/",
		"POST /meters/search",
		"GET /meters/:id",
		"POST /meters/",
		"POST /comments/search/:workOrderId",
		"GET /comments/count/:workOrderId",
		"POST /comments/",
		"POST /files/upload",
		"POST /files/search",
		"GET /files/:id",
		"POST /preventive-maintenances/search",
		"GET /preventive-maintenances/:id",
		"POST /preventive-maintenances/",
		"POST /preventive-maintenances/:id/trigger-work-order",
		"POST /teams/search",
		"GET /teams/:id",
		"POST /teams/",
		"POST /vendors/search",
		"GET /vendors/:id",
		"POST /vendors/",
		"POST /customers/search",
		"GET /customers/:id",
		"POST /customers/",
		"GET /notifications/",
		"POST /notifications/search",
		"GET /notifications/read-all",
		"POST /users/search",
		"GET /users/:id",
		"POST /users/invite",
		"PATCH /users/:id",
		"GET /roles/",
		"GET /roles/:id",
		"POST /roles/",
		"GET /companies/:id",
		"PATCH /companies/:id",
		"GET /custom-fields/",
		"GET /custom-fields/:id",
		"POST /custom-fields/",
		"GET /labors/:id",
		"GET /labors/work-order/:id",
		"POST /labors/",
		"GET /tasks/:id",
		"GET /tasks/work-order/:id",
		"POST /tasks/",
		"PATCH /tasks/:id",
		"GET /readings/meter/:id",
		"POST /readings/",
		"GET /asset-downtimes/:id",
		"GET /asset-downtimes/asset/:id",
		"POST /asset-downtimes/",
		"GET /work-order-histories/:id",
		"GET /work-order-histories/work-order/:id",
		"GET /additional-costs/:id",
		"GET /additional-costs/work-order/:id",
		"POST /additional-costs/",
		"GET /asset-categories/",
		"GET /asset-categories/:id",
		"POST /asset-categories/",
		"GET /part-categories/",
		"POST /part-categories/",
		"GET /work-order-categories/",
		"POST /work-order-categories/",
		"GET /purchase-order-categories/",
		"POST /purchase-order-categories/",
		"GET /meter-categories/",
		"POST /meter-categories/",
		"GET /part-quantities/:id",
		"GET /part-quantities/work-order/:id",
		"POST /part-quantities/",
		"GET /relations/work-order/:id",
		"POST /relations/",
		"GET /schedules/:id",
		"PATCH /schedules/:id",
		"GET /work-order-configurations/:id",
		"GET /work-order-request-configurations/:id",
		"GET /work-order-meter-triggers/:id",
		"POST /work-order-meter-triggers/",
		"GET /multi-parts/",
		"POST /multi-parts/",
		"GET /company-settings/:id",
		"GET /user-settings/:id",
		"PATCH /user-settings/:id",
		"PATCH /ui-configurations/",
		"GET /time-categories/",
		"POST /time-categories/",
		"GET /cost-categories/",
		"POST /cost-categories/",
		"POST /api-keys/search",
		"POST /api-keys/",
		"GET /api-keys/:id",
		"POST /import/work-orders",
		"POST /import/assets",
		"GET /export/work-orders",
		"GET /export/assets",
		"POST /analytics/work-orders/complete/overview",
		"POST /analytics/work-orders/incomplete/overview",
		"POST /analytics/assets/overview",
		"POST /analytics/parts/consumptions/overview",
		"GET /workload/overview",
		"GET /workload/unscheduled",
		"POST /request-portals/search",
		"POST /request-portals/",
		"GET /request-portals/:id",
		"DELETE /demo/demo-data",
		"GET /shift-configurations/users",
	}

	registered := map[string]bool{}
	for _, r := range app.GetRoutes() {
		registered[r.Method+" "+r.Path] = true
	}

	missing := []string{}
	for _, want := range required {
		if !registered[want] {
			missing = append(missing, want)
		}
	}
	if len(missing) > 0 {
		t.Errorf("route hilang: %v", missing)
	}
	t.Logf("total %d route terdaftar", len(registered))
}
