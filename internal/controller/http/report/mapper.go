package report

import (
	"skipper-backend/internal/domain"
	domainreport "skipper-backend/internal/domain/report"
)

func createToInput(request CreateRequest) domainreport.CreateInput {
	return domainreport.CreateInput{
		TargetType: request.TargetType,
		TargetID:   request.TargetID,
		Reason:     request.Reason,
	}
}

func adminListToFilter(request AdminListRequest) domainreport.AdminFilter {
	return domainreport.AdminFilter{
		Status:     request.Status,
		TargetType: request.TargetType,
	}
}

func updateToInput(request UpdateRequest) domainreport.UpdateInput {
	input := domainreport.UpdateInput{
		Status: request.Status,
	}
	if request.Decision != nil {
		input.Decision = &domainreport.DecisionInput{
			Action:  request.Decision.Action,
			Comment: request.Decision.Comment,
			Fields:  request.Decision.Fields,
		}
	}
	return input
}

func receiptToResponse(item domain.Report) ReceiptResponse {
	return ReceiptResponse{
		ID:        item.ID,
		Status:    item.Status,
		CreatedAt: item.CreatedAt,
	}
}

func summaryToResponse(item domain.Report) SummaryResponse {
	return SummaryResponse{
		ReceiptResponse: receiptToResponse(item),
		TargetType:      item.TargetType,
		TargetID:        item.TargetID,
	}
}

func decisionToResponse(decision domain.ReportDecision) DecisionResponse {
	return DecisionResponse{
		Action:    decision.Action,
		Comment:   decision.Comment,
		DecidedAt: decision.DecidedAt,
	}
}

func detailsToResponse(item domain.Report) DetailsResponse {
	response := DetailsResponse{
		SummaryResponse: summaryToResponse(item),
		Reason:          item.Reason,
	}
	if item.Decision != nil {
		decision := decisionToResponse(*item.Decision)
		response.Decision = &decision
	}
	return response
}

func adminSummaryToResponse(item domain.Report) AdminSummaryResponse {
	return AdminSummaryResponse{
		SummaryResponse: summaryToResponse(item),
		AdminID:         item.AdminID,
	}
}

func adminDetailsToResponse(item domain.Report) AdminDetailsResponse {
	response := AdminDetailsResponse{
		AdminSummaryResponse: adminSummaryToResponse(item),
		ReporterID:           item.ReporterID,
		Reason:               item.Reason,
	}
	if item.Decision != nil {
		response.Decision = &AdminDecisionResponse{
			DecisionResponse: decisionToResponse(*item.Decision),
			AdminID:          *item.AdminID,
			Fields:           item.Decision.Fields,
		}
	}
	return response
}
