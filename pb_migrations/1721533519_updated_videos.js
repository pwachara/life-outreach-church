/// <reference path="../pb_data/types.d.ts" />
migrate((db) => {
  const dao = new Dao(db)
  const collection = dao.findCollectionByNameOrId("p2ndjh1ub16tnnf")

  // add
  collection.schema.addField(new SchemaField({
    "system": false,
    "id": "o3wlmxzm",
    "name": "date",
    "type": "date",
    "required": false,
    "presentable": false,
    "unique": false,
    "options": {
      "min": "",
      "max": ""
    }
  }))

  return dao.saveCollection(collection)
}, (db) => {
  const dao = new Dao(db)
  const collection = dao.findCollectionByNameOrId("p2ndjh1ub16tnnf")

  // remove
  collection.schema.removeField("o3wlmxzm")

  return dao.saveCollection(collection)
})
