// Package lmod provides Lmod executable discovery, version detection, and output parsing for Lmod.
//
// [FindModule] and [FindSpider] locate the `module` and `spider` executables using
// standard Lmod environment variables. The [FetchModuleVersion] and [FetchSpiderVersion]
// functions provide version identification for the discovered commands which are then used
// by [ParseInventory] to convert Lmod package data into an `models.Inventory` components.
package lmod
