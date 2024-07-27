/// <reference path="../pb_data/types.d.ts" />
migrate((db) => {
  const dao = new Dao(db)
  const collection = dao.findCollectionByNameOrId("p2ndjh1ub16tnnf")

  // remove
  collection.schema.removeField("j2b0hdph")

  return dao.saveCollection(collection)
}, (db) => {
  const dao = new Dao(db)
  const collection = dao.findCollectionByNameOrId("p2ndjh1ub16tnnf")

  // add
  collection.schema.addField(new SchemaField({
    "system": false,
    "id": "j2b0hdph",
    "name": "description",
    "type": "editor",
    "required": false,
    "presentable": false,
    "unique": false,
    "options": {
      "convertUrls": false
    }
  }))

  return dao.saveCollection(collection)
})
