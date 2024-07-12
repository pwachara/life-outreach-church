/// <reference path="../pb_data/types.d.ts" />
migrate((db) => {
  const dao = new Dao(db)
  const collection = dao.findCollectionByNameOrId("ci00ioawklpelgx")

  // add
  collection.schema.addField(new SchemaField({
    "system": false,
    "id": "l6xgr6xd",
    "name": "image",
    "type": "file",
    "required": false,
    "presentable": false,
    "unique": false,
    "options": {
      "mimeTypes": [],
      "thumbs": [],
      "maxSelect": 1,
      "maxSize": 5242880,
      "protected": false
    }
  }))

  return dao.saveCollection(collection)
}, (db) => {
  const dao = new Dao(db)
  const collection = dao.findCollectionByNameOrId("ci00ioawklpelgx")

  // remove
  collection.schema.removeField("l6xgr6xd")

  return dao.saveCollection(collection)
})
