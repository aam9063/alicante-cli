package mcp

import "github.com/aam9063/alicante-cli/internal/app"

// readTools lists the builders of every read-only tool the server serves,
// in §9 order plus the parity gaps of MCP-05 (grants_list, air, tram_*,
// pools_list, recycling_*, pharmacies). The tramitar tools live in their
// own list because only --allow-tramitar registers them (D-16).
//
// The universal search matches over the command index the composition root
// handed to the app (internal/cli owns the grouped index of §5.4 and builds
// the app with app.WithCommandIndex); a registry built over an app without
// one still answers the regs index, with zero command hits.
func readTools() []func(*app.App) Tool {
	return []func(*app.App) Tool{
		toolAppointmentsServices,
		toolAppointmentsSlots,
		toolAppointmentsNext,
		toolAppointmentShow,
		toolProceduresSearch,
		toolProcedureShow,
		toolAccessLink,
		toolNoticesList,
		toolRegsList,
		toolRegsSearch,
		toolRegShow,
		toolRegsDrafts,
		toolUrbanRegsSearch,
		toolJobsList,
		toolJobShow,
		toolBulletinList,
		toolCouncilNext,
		toolCouncilShow,
		toolContractsList,
		toolBudgetShow,
		toolTaxesCalendar,
		toolHolidays,
		toolDeadlineCompute,
		toolNews,
		toolEvents,
		toolBusStops,
		toolBusArrivals,
		toolBusRoute,
		toolBeaches,
		toolZbe,
		toolPlaces,
		toolPlaceShow,
		toolStreet,
		toolSportsFacilities,
		toolSportsAccount,
		toolSportsTrack,
		toolSportsCalendar,
		toolSportsCourses,
		toolSportsSwim,
		toolSportsPrices,
		toolSportsRefund,
		toolSportsEntities,
		toolHousingPrograms,
		toolHousingRequirements,
		toolHousingCensus,
		toolHousingCalls,
		toolHousingPromotions,
		toolWaterOutages,
		toolTowing,
		toolLostFound,
		toolReportIssue,
		toolDoctor,
		toolSearch,
		toolGrantsList,
		toolAir,
		toolTramStops,
		toolTramArrivals,
		toolPoolsList,
		toolRecyclingEcoparks,
		toolRecyclingBulky,
		toolPharmacies,
	}
}
