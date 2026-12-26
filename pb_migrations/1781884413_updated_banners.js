/// <reference path="../pb_data/types.d.ts" />
migrate((app) => {
  const collection = app.findCollectionByNameOrId("i356t7x988r2mkq")

  // add field
  collection.fields.addAt(4, new Field({
    "help": "",
    "hidden": false,
    "id": "file2372853772",
    "maxSelect": 0,
    "maxSize": 0,
    "mimeTypes": null,
    "name": "imagePortrait",
    "presentable": false,
    "protected": false,
    "required": false,
    "system": false,
    "thumbs": null,
    "type": "file"
  }))

  return app.save(collection)
}, (app) => {
  const collection = app.findCollectionByNameOrId("i356t7x988r2mkq")

  // remove field
  collection.fields.removeById("file2372853772")

  return app.save(collection)
})
