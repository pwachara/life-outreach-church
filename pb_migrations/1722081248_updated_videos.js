/// <reference path="../pb_data/types.d.ts" />
migrate((db) => {
  const dao = new Dao(db)
  const collection = dao.findCollectionByNameOrId("p2ndjh1ub16tnnf")

  // add
  collection.schema.addField(new SchemaField({
    "system": false,
    "id": "zib9jus9",
    "name": "embededLink",
    "type": "text",
    "required": false,
    "presentable": false,
    "unique": false,
    "options": {
      "min": null,
      "max": null,
      "pattern": ""
    }
  }))

  return dao.saveCollection(collection)
}, (db) => {
  const dao = new Dao(db)
  const collection = dao.findCollectionByNameOrId("p2ndjh1ub16tnnf")

  // remove
  collection.schema.removeField("zib9jus9")

  return dao.saveCollection(collection)
})
