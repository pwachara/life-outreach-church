/// <reference path="../pb_data/types.d.ts" />
migrate((db) => {
  const dao = new Dao(db)
  const collection = dao.findCollectionByNameOrId("ci00ioawklpelgx")

  // remove
  collection.schema.removeField("kbt5oixb")

  // add
  collection.schema.addField(new SchemaField({
    "system": false,
    "id": "pocfv1fq",
    "name": "details",
    "type": "editor",
    "required": false,
    "presentable": false,
    "unique": false,
    "options": {
      "convertUrls": false
    }
  }))

  // add
  collection.schema.addField(new SchemaField({
    "system": false,
    "id": "pq9zjpmq",
    "name": "description",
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
  const collection = dao.findCollectionByNameOrId("ci00ioawklpelgx")

  // add
  collection.schema.addField(new SchemaField({
    "system": false,
    "id": "kbt5oixb",
    "name": "description",
    "type": "editor",
    "required": false,
    "presentable": false,
    "unique": false,
    "options": {
      "convertUrls": false
    }
  }))

  // remove
  collection.schema.removeField("pocfv1fq")

  // remove
  collection.schema.removeField("pq9zjpmq")

  return dao.saveCollection(collection)
})
