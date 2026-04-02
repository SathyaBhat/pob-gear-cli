// Package pob defines the XML types for a Path of Building Community Fork build document.
package pob

import "encoding/xml"

// Build is the root element of a PoB XML document.
type Build struct {
	XMLName xml.Name  `xml:"PathOfBuilding"`
	Items   Items     `xml:"Items"`
	Build   BuildInfo `xml:"Build"`
}

// BuildInfo contains high-level build metadata.
type BuildInfo struct {
	Level           string `xml:"level,attr"`
	ClassName       string `xml:"className,attr"`
	AscendClassName string `xml:"ascendClassName,attr"`
}

// Items is the <Items> element containing all equipped items and slots.
type Items struct {
	ActiveItemSet      string `xml:"activeItemSet,attr"`
	UseSecondWeaponSet string `xml:"useSecondWeaponSet,attr"`
	ItemList           []Item `xml:"Item"`
	// Top-level legacy slots (before ItemSet existed)
	LegacySlots []Slot    `xml:"Slot"`
	ItemSets    []ItemSet `xml:"ItemSet"`
}

// Item is a raw item stored as text content inside <Item id="N">.
type Item struct {
	ID      int    `xml:"id,attr"`
	RawText string `xml:",chardata"`
}

// Slot maps a slot name to an item ID.
type Slot struct {
	Name   string `xml:"name,attr"`
	ItemID int    `xml:"itemId,attr"`
}

// ItemSet is a named set of slots (active or swap weapon set).
type ItemSet struct {
	ID                 string `xml:"id,attr"`
	Title              string `xml:"title,attr"`
	UseSecondWeaponSet string `xml:"useSecondWeaponSet,attr"`
	Slots              []Slot `xml:"Slot"`
}
