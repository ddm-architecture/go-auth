package routes

// LoadRoutes godoc
func (r *Routes) LoadRoutes() {
	group := r.router.Group("/api/auth")

	group.POST("/sign-in", r.controller.SignIn)
}
