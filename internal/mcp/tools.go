package mcp

import "github.com/aam9063/alicante-cli/internal/app"

// readTools lists the builders of every tool the server serves today, in §9
// order. The read tools of §9 whose use case does not exist yet stay out
// until their task lands (S6): grants_list waits for SUBV-01,
// transit_arrivals and air wait for Ola 6, and doctor has no use case in
// internal/app yet. The tramitar tools of MCP-04 and their destructiveHint
// come later: with --allow-tramitar the registry only opens the door, nothing
// walks through it until then.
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
	}
}
