/// <reference path="../pb_data/types.d.ts" />
migrate((app) => {
  const collection = app.findCollectionByNameOrId("i356t7x988r2mkq")

  // update collection data
  unmarshal({
    "indexes": [
      "CREATE UNIQUE INDEX idx_banners_single_active\nON banners (active)\nWHERE active = TRUE;"
    ]
  }, collection)

  return app.save(collection)
}, (app) => {
  const collection = app.findCollectionByNameOrId("i356t7x988r2mkq")

  // update collection data
  unmarshal({
    "indexes": []
  }, collection)

  return app.save(collection)
})
