"use strict";

// Render the JSON wire schema exported by the Go algorithm alongside its values.
const ProtocolTable = (() => {
  const hints = {
    id: "Identifier",
    type: "Interchange type",
    center: "Center coordinates · m",
    direction: "Main heading",
    ports: "Directed ports",
    constraints: "Geometry constraints",
    conditions:
      "Required design inputs: approach lengths, lane dimensions, orientation and speed (m/s)",
    terminals: "Directed entrance and exit mouths for diamond cross streets",
    boundary_ways:
      "Existing ways considered when connecting lanes at the boundary",
    nodes: "Nodes",
    ways: "Roads",
    layout: "Layout metrics",
    solved_layout: "Solved parameters",
    geometry_version: "Geometry version",
    interchange: "Interchange configuration",
    position: "Coordinates · m",
    forward: "Forward direction",
    up: "Up vector",
    lanes: "Lane count",
    lane_width: "Lane width · m",
  };

  function typeLabel(schema) {
    if (schema.type === "vec3") return "[x, y, z]";
    if (schema.type === "array") return typeLabel(schema.element) + "[]";
    if (schema.type === "map")
      return "map<string, " + typeLabel(schema.element) + ">";
    return schema.type;
  }

  function validate(schema, value, path) {
    if (schema.type === "JSON") return;
    if (schema.fields || schema.element) {
      const array = schema.type === "array" || schema.type === "vec3";
      if (
        schema.type === "vec3" &&
        (!Array.isArray(value) || value.length !== 3)
      )
        throw Error(path + " requires three coordinates");
      if (
        value === null ||
        typeof value !== "object" ||
        Array.isArray(value) !== array
      )
        throw Error(path + " must be " + typeLabel(schema));
      if (schema.fields) {
        for (const key of Object.keys(value)) {
          const field = schema.fields.find((item) => item.name === key);
          if (!field) throw Error(path + "." + key + " is outside the schema");
          validate(field.schema, value[key], path + "." + key);
        }
        for (const field of schema.fields) {
          if (!field.optional && !Object.hasOwn(value, field.name))
            throw Error(path + " is missing " + field.name);
        }
      } else {
        for (const [key, child] of Object.entries(value))
          validate(schema.element, child, path + "." + key);
      }
      return;
    }
    const valid =
      schema.type === "bool"
        ? typeof value === "boolean"
        : schema.type === "string"
          ? typeof value === "string"
          : Number.isFinite(value) &&
            (!schema.type.includes("int") || Number.isInteger(value));
    if (!valid) throw Error(path + " must be " + schema.type);
  }

  function create(body, schema, onEdit) {
    const collapsed = new Set();
    let root;
    function draw(value, force = false) {
      if (!onEdit && value === root && !force) return;
      root = value;
      const rows = document.createDocumentFragment();
      function walk(parent, key, spec, path, label, optional) {
        const value = parent?.[key];
        if (
          spec.type === "JSON" &&
          value !== null &&
          typeof value === "object"
        ) {
          spec = Array.isArray(value)
            ? { type: "array", element: { type: "JSON" } }
            : { type: "map", element: { type: "JSON" } };
        }
        const group = Boolean(spec.fields || spec.element);
        const row = document.createElement("tr");
        const name = row.insertCell();
        const token = JSON.stringify(path);
        if (group) {
          const toggle = document.createElement("button");
          toggle.className = "fold";
          toggle.textContent = label + (collapsed.has(token) ? " ▸" : " ▾");
          toggle.setAttribute("aria-expanded", String(!collapsed.has(token)));
          toggle.onclick = () => {
            if (!collapsed.delete(token)) collapsed.add(token);
            draw(root, true);
          };
          name.append(toggle);
        } else name.textContent = label;
        name.title = label;
        const type = row.insertCell();
        type.textContent = typeLabel(spec) + (optional ? "?" : "");
        type.title = hints[key] || typeLabel(spec);
        const cell = row.insertCell();
        if (onEdit && parent != null) {
          const input = document.createElement(
            group || spec.type === "JSON" ? "textarea" : "input",
          );
          input.setAttribute("aria-label", label);
          input.rows = 1;
          input.placeholder = optional ? "Unset" : "";
          input.value =
            value === undefined
              ? ""
              : typeof value === "string" && spec.type === "string"
                ? value
                : JSON.stringify(value);
          input.onchange = () => {
            try {
              const remove = optional && input.value === "";
              const next = remove
                ? undefined
                : spec.type === "string"
                  ? input.value
                  : JSON.parse(input.value);
              if (!remove) validate(spec, next, label);
              onEdit(path, next);
              input.setCustomValidity("");
            } catch (error) {
              input.setCustomValidity(error.message);
              input.reportValidity();
            }
          };
          input.oninput = () => input.setCustomValidity("");
          cell.append(input);
        } else {
          cell.textContent =
            value == null
              ? "—"
              : group
                ? Object.keys(value).length + " entries"
                : typeof value === "object"
                  ? JSON.stringify(value)
                  : String(value);
        }
        rows.append(row);
        if (!group || collapsed.has(token)) return;
        if (spec.fields) {
          for (const field of spec.fields)
            walk(
              value,
              field.name,
              field.schema,
              [...path, field.name],
              label + "." + field.name,
              field.optional,
            );
        } else {
          if (spec.type === "vec3" && value == null) {
            for (let i = 0; i < 3; i++)
              walk(
                undefined,
                i,
                spec.element,
                [...path, i],
                label + "[" + i + "]",
                false,
              );
          } else if (!Object.keys(value || {}).length) {
            const example = spec.type === "map" ? "{key}" : "[element]";
            walk(
              undefined,
              example,
              spec.element,
              [...path, example],
              label + (spec.type === "map" ? "[{key}]" : "[]"),
              false,
            );
          }
          for (const entry of Object.keys(value || {}))
            walk(
              value,
              entry,
              spec.element,
              [...path, entry],
              label +
                "[" +
                (spec.type !== "map" ? entry : JSON.stringify(entry)) +
                "]",
              false,
            );
        }
      }
      for (const field of schema.fields)
        walk(
          root,
          field.name,
          field.schema,
          [field.name],
          field.name,
          field.optional,
        );
      body.replaceChildren(rows);
    }
    return { draw };
  }
  return { create };
})();
