import { describe, expect, it } from "vitest";

import {
  categoryFromPlaceTypes,
  googleMapsUrl,
  subjectFromGeocode,
} from "@/lib/places";

describe("categoryFromPlaceTypes", () => {
  const cases: Array<{
    name: string;
    types: readonly string[] | undefined;
    expected: string;
  }> = [
    {
      name: "returns empty string when types is undefined",
      types: undefined,
      expected: "",
    },
    {
      name: "returns empty string when types is empty",
      types: [],
      expected: "",
    },
    {
      name: "maps a known specific type to its label",
      types: ["restaurant", "food", "point_of_interest", "establishment"],
      expected: "Restaurant",
    },
    {
      name: "prefers the first known label, even if a later one also matches",
      types: ["bakery", "cafe", "food"],
      expected: "Bakery",
    },
    {
      name: "maps cafe correctly",
      types: ["cafe", "food", "establishment"],
      expected: "Cafe",
    },
    {
      name: "maps clothing_store to Store",
      types: ["clothing_store", "store", "point_of_interest", "establishment"],
      expected: "Store",
    },
    {
      name: "skips generic types and falls back to the first specific one",
      types: ["point_of_interest", "establishment", "food", "bowling_alley"],
      expected: "Bowling Alley",
    },
    {
      name: "title-cases an unknown specific type when no mapping exists",
      types: ["zoo"],
      expected: "Zoo",
    },
    {
      name: "title-cases multi-word unknown types with underscores",
      types: ["amusement_park"],
      expected: "Amusement Park",
    },
    {
      name: "returns empty when only generic types are present",
      types: ["point_of_interest", "establishment", "food"],
      expected: "",
    },
    {
      name: "maps lodging to Hotel",
      types: ["lodging"],
      expected: "Hotel",
    },
    {
      name: "maps tourist_attraction to Attraction",
      types: ["tourist_attraction", "point_of_interest"],
      expected: "Attraction",
    },
  ];

  it.each(cases)("$name", ({ types, expected }) => {
    expect(categoryFromPlaceTypes(types)).toBe(expected);
  });
});

describe("subjectFromGeocode", () => {
  const cases: Array<{
    name: string;
    formatted: string;
    components: Parameters<typeof subjectFromGeocode>[1];
    expected: string;
  }> = [
    {
      name: "uses first comma segment when components empty",
      formatted: "Foo Bar, Athens, Greece",
      components: [],
      expected: "Foo Bar",
    },
    {
      name: "uses establishment long_name when present",
      formatted: "Mesogeion 154, Athens",
      components: [
        { long_name: "General Hospital", types: ["establishment"] },
        { long_name: "Mesogeion", types: ["route"] },
      ],
      expected: "General Hospital",
    },
    {
      name: "falls through to route when no establishment",
      formatted: "Mesogeion, Athens",
      components: [{ long_name: "Mesogeion", types: ["route"] }],
      expected: "Mesogeion",
    },
    {
      name: "undefined components falls back to formatted first segment",
      formatted: "Only Address Line",
      components: undefined,
      expected: "Only Address Line",
    },
  ];

  it.each(cases)("$name", ({ formatted, components, expected }) => {
    expect(subjectFromGeocode(formatted, components)).toBe(expected);
  });
});

describe("googleMapsUrl", () => {
  it("returns a Maps search URL with api=1 + comma-joined coords", () => {
    expect(googleMapsUrl(37.9838, 23.7275)).toBe(
      "https://www.google.com/maps/search/?api=1&query=37.9838%2C23.7275",
    );
  });

  it("rounds coordinates to 6 decimals to keep URLs short", () => {
    expect(googleMapsUrl(37.98381234567, 23.72751234567)).toBe(
      "https://www.google.com/maps/search/?api=1&query=37.983812%2C23.727512",
    );
  });

  it("falls back to the bare maps domain for non-finite values", () => {
    expect(googleMapsUrl(Number.NaN, 23.7275)).toBe("https://www.google.com/maps");
    expect(googleMapsUrl(37.9838, Number.POSITIVE_INFINITY)).toBe(
      "https://www.google.com/maps",
    );
  });
});
