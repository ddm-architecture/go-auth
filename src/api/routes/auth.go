package routes

// LoadAuthRoutes godoc
func (r *Routes) LoadAuthRoutes() {
	group := r.router.Group("/api/auth/")

	group.POST("/sign-in", r.controller.SignIn)
}
