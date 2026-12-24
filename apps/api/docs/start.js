SwaggerUIBundle({
  deepLinking: true,
  dom_id: "#docs",
  queryConfigEnabled: false, // Otherwise a link could make this page show someone else's API.
  url: "swagger.yaml",
  validatorUrl: null, // Otherwise it may send the API's address to swagger.io.
});
