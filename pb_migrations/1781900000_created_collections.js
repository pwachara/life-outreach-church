/// <reference path="../pb_data/types.d.ts" />
migrate((app) => {
  // Create the banners collection if it does not exist yet.
  let banners;
  try {
    banners = app.findCollectionByNameOrId("i356t7x988r2mkq");
  } catch (e) {
    banners = null;
  }

  if (!banners) {
    const collection = new Collection({
      "id": "i356t7x988r2mkq",
      "name": "banners",
      "type": "base",
      "system": false,
      "listRule": "",
      "viewRule": "",
      "createRule": "@request.auth.id!=\"\"",
      "updateRule": "@request.auth.id!=\"\"",
      "deleteRule": "@request.auth.id!=\"\"",
      "fields": [
        {
          "autogeneratePattern": "[a-z0-9]{15}",
          "hidden": false,
          "id": "text3208210256",
          "max": 15,
          "min": 15,
          "name": "id",
          "pattern": "^[a-z0-9]+$",
          "presentable": false,
          "primaryKey": true,
          "required": true,
          "system": true,
          "type": "text"
        },
        {
          "autogeneratePattern": "",
          "help": "",
          "hidden": false,
          "id": "mktjhhtf",
          "max": 0,
          "min": 0,
          "name": "name",
          "pattern": "",
          "presentable": false,
          "primaryKey": false,
          "required": true,
          "system": false,
          "type": "text"
        },
        {
          "help": "",
          "hidden": false,
          "id": "rnroqi72",
          "maxSelect": 1,
          "maxSize": 5242880,
          "mimeTypes": [],
          "name": "image",
          "presentable": false,
          "protected": false,
          "required": true,
          "system": false,
          "thumbs": [],
          "type": "file"
        },
        {
          "help": "",
          "hidden": false,
          "id": "ioqwraj7",
          "name": "active",
          "presentable": false,
          "required": false,
          "system": false,
          "type": "bool"
        },
        {
          "help": "",
          "hidden": false,
          "id": "file2372853772",
          "maxSelect": 1,
          "maxSize": 10485760,
          "mimeTypes": [],
          "name": "imagePortrait",
          "presentable": false,
          "protected": false,
          "required": false,
          "system": false,
          "thumbs": [],
          "type": "file"
        },
        {
          "hidden": false,
          "id": "autodate2990389176",
          "name": "created",
          "onCreate": true,
          "onUpdate": false,
          "presentable": false,
          "system": false,
          "type": "autodate"
        },
        {
          "hidden": false,
          "id": "autodate3332085495",
          "name": "updated",
          "onCreate": true,
          "onUpdate": true,
          "presentable": false,
          "system": false,
          "type": "autodate"
        }
      ],
      "indexes": []
    });

    app.save(collection);
  }

  // Create the events collection if it does not exist yet.
  let events;
  try {
    events = app.findCollectionByNameOrId("ci00ioawklpelgx");
  } catch (e) {
    events = null;
  }

  if (!events) {
    const collection = new Collection({
      "id": "ci00ioawklpelgx",
      "name": "events",
      "type": "base",
      "system": false,
      "listRule": "",
      "viewRule": "",
      "createRule": "@request.auth.id!=\"\"",
      "updateRule": "@request.auth.id!=\"\"",
      "deleteRule": "@request.auth.id!=\"\"",
      "fields": [
        {
          "autogeneratePattern": "[a-z0-9]{15}",
          "hidden": false,
          "id": "text3208210256",
          "max": 15,
          "min": 15,
          "name": "id",
          "pattern": "^[a-z0-9]+$",
          "presentable": false,
          "primaryKey": true,
          "required": true,
          "system": true,
          "type": "text"
        },
        {
          "autogeneratePattern": "",
          "hidden": false,
          "id": "iq6zhaio",
          "max": 0,
          "min": 0,
          "name": "name",
          "pattern": "",
          "presentable": false,
          "primaryKey": false,
          "required": false,
          "system": false,
          "type": "text"
        },
        {
          "autogeneratePattern": "",
          "hidden": false,
          "id": "pq9zjpmq",
          "max": 0,
          "min": 0,
          "name": "description",
          "pattern": "",
          "presentable": false,
          "primaryKey": false,
          "required": false,
          "system": false,
          "type": "text"
        },
        {
          "hidden": false,
          "id": "0flintl0",
          "max": "",
          "min": "",
          "name": "date",
          "presentable": false,
          "required": false,
          "system": false,
          "type": "date"
        },
        {
          "convertURLs": false,
          "hidden": false,
          "id": "pocfv1fq",
          "name": "details",
          "presentable": false,
          "required": false,
          "system": false,
          "type": "editor"
        },
        {
          "hidden": false,
          "id": "l6xgr6xd",
          "maxSelect": 1,
          "maxSize": 5242880,
          "mimeTypes": [],
          "name": "image",
          "presentable": false,
          "protected": false,
          "required": false,
          "system": false,
          "thumbs": [],
          "type": "file"
        },
        {
          "hidden": false,
          "id": "autodate2990389176",
          "name": "created",
          "onCreate": true,
          "onUpdate": false,
          "presentable": false,
          "system": false,
          "type": "autodate"
        },
        {
          "hidden": false,
          "id": "autodate3332085495",
          "name": "updated",
          "onCreate": true,
          "onUpdate": true,
          "presentable": false,
          "system": false,
          "type": "autodate"
        }
      ],
      "indexes": []
    });

    app.save(collection);
  }

  // Create the videos collection if it does not exist yet.
  let videos;
  try {
    videos = app.findCollectionByNameOrId("p2ndjh1ub16tnnf");
  } catch (e) {
    videos = null;
  }

  if (!videos) {
    const collection = new Collection({
      "id": "p2ndjh1ub16tnnf",
      "name": "videos",
      "type": "base",
      "system": false,
      "listRule": "",
      "viewRule": "",
      "createRule": "@request.auth.id!=\"\"",
      "updateRule": "@request.auth.id!=\"\"",
      "deleteRule": "@request.auth.id!=\"\"",
      "fields": [
        {
          "autogeneratePattern": "[a-z0-9]{15}",
          "hidden": false,
          "id": "text3208210256",
          "max": 15,
          "min": 15,
          "name": "id",
          "pattern": "^[a-z0-9]+$",
          "presentable": false,
          "primaryKey": true,
          "required": true,
          "system": true,
          "type": "text"
        },
        {
          "autogeneratePattern": "",
          "hidden": false,
          "id": "22o6lnc6",
          "max": 0,
          "min": 0,
          "name": "title",
          "pattern": "",
          "presentable": false,
          "primaryKey": false,
          "required": false,
          "system": false,
          "type": "text"
        },
        {
          "autogeneratePattern": "",
          "hidden": false,
          "id": "zib9jus9",
          "max": 0,
          "min": 0,
          "name": "embededLink",
          "pattern": "",
          "presentable": false,
          "primaryKey": false,
          "required": false,
          "system": false,
          "type": "text"
        },
        {
          "hidden": false,
          "id": "o3wlmxzm",
          "max": "",
          "min": "",
          "name": "date",
          "presentable": false,
          "required": false,
          "system": false,
          "type": "date"
        },
        {
          "hidden": false,
          "id": "autodate2990389176",
          "name": "created",
          "onCreate": true,
          "onUpdate": false,
          "presentable": false,
          "system": false,
          "type": "autodate"
        },
        {
          "hidden": false,
          "id": "autodate3332085495",
          "name": "updated",
          "onCreate": true,
          "onUpdate": true,
          "presentable": false,
          "system": false,
          "type": "autodate"
        }
      ],
      "indexes": []
    });

    app.save(collection);
  }
}, (app) => {
  // Roll back: delete the collections if they exist.
  for (const id of ["i356t7x988r2mkq", "ci00ioawklpelgx", "p2ndjh1ub16tnnf"]) {
    try {
      const collection = app.findCollectionByNameOrId(id);
      app.delete(collection);
    } catch (e) {
      // Collection does not exist; nothing to delete.
    }
  }
});
