package core

import (
	"fmt"
	"math"
	"sort"
)

func buildMonthResult(staff StaffRule, projects []ProjectRule, days []AttendanceDay, global GlobalConfig) (MonthResult, error) {
	if len(projects) == 0 {
		return MonthResult{}, fmt.Errorf("人员 %s 未配置启用项目", staff.StaffID)
	}

	workingIndexes := make([]int, 0, len(days))
	monthlyTotal := 0.0
	for i, day := range days {
		if day.AttendanceStatus == global.AttendanceRules.WorkStatusText && day.WorkHours > 0 {
			workingIndexes = append(workingIndexes, i)
			monthlyTotal += day.WorkHours
		}
	}
	monthlyTotal = roundHours(monthlyTotal)
	researchTarget := roundHours(monthlyTotal * staff.ResearchRatio)
	month := days[0].Month

	projectTargets := buildProjectTargets(staff, projects, researchTarget)
	dailyTargets := buildDailyTargets(days, workingIndexes, staff.ResearchRatio, researchTarget)
	allocations := allocateProjectHours(days, workingIndexes, projectTargets, dailyTargets, staff, global)

	finalRows := make([]FinalRow, 0, len(days)+len(allocations)*2)
	allocatedByProject := make([]float64, len(projects))
	allocatedTotal := 0.0
	for dayIndex, day := range days {
		dayAllocations := allocations[dayIndex]
		if len(dayAllocations) == 0 {
			finalRows = append(finalRows, FinalRow{
				StaffID:          day.StaffID,
				StaffName:        day.StaffName,
				Date:             day.Date,
				AttendanceStatus: day.AttendanceStatus,
				ResearchHours:    0,
				DayWorkHours:     day.WorkHours,
			})
			continue
		}
		projectIndexes := make([]int, 0, len(dayAllocations))
		for projectIndex := range dayAllocations {
			projectIndexes = append(projectIndexes, projectIndex)
		}
		sort.Ints(projectIndexes)
		for _, projectIndex := range projectIndexes {
			hours := roundHours(dayAllocations[projectIndex])
			if hours <= 0 {
				continue
			}
			project := projects[projectIndex]
			allocatedByProject[projectIndex] += hours
			allocatedTotal += hours
			finalRows = append(finalRows, FinalRow{
				StaffID:          day.StaffID,
				StaffName:        day.StaffName,
				ProjectCode:      project.Code,
				ProjectName:      project.Name,
				CostCenter:       project.CostCenter,
				Date:             day.Date,
				AttendanceStatus: day.AttendanceStatus,
				ResearchHours:    hours,
				DayWorkHours:     day.WorkHours,
			})
		}
	}

	allocatedTotal = roundHours(allocatedTotal)
	projectRows := make([]ProjectValidation, 0, len(projects))
	for i, project := range projects {
		diff := roundHours(allocatedByProject[i] - projectTargets[i])
		result := "通过"
		if math.Abs(diff) > 0.1 {
			result = "提示"
		}
		projectRows = append(projectRows, ProjectValidation{
			StaffID:        staff.StaffID,
			StaffName:      staff.StaffName,
			Month:          month,
			ProjectCode:    project.Code,
			ProjectName:    project.Name,
			ProjectShare:   shareForProject(projects, i),
			TargetHours:    roundHours(projectTargets[i]),
			AllocatedHours: roundHours(allocatedByProject[i]),
			DiffHours:      diff,
			Result:         result,
		})
	}

	summary := MonthSummary{
		StaffID:        staff.StaffID,
		StaffName:      staff.StaffName,
		Month:          month,
		MonthlyTotal:   monthlyTotal,
		ResearchRatio:  staff.ResearchRatio,
		ResearchTarget: researchTarget,
		AllocatedTotal: allocatedTotal,
		WorkingDays:    len(workingIndexes),
		LeaveDays:      len(days) - len(workingIndexes),
		ProjectRows:    projectRows,
	}
	return MonthResult{Staff: staff, Month: month, FinalRows: finalRows, Summary: summary, ProjectRules: projects}, nil
}

func buildProjectTargets(staff StaffRule, projects []ProjectRule, researchTarget float64) []float64 {
	targets := make([]float64, len(projects))
	sumShare := 0.0
	for _, project := range projects {
		sumShare += project.ResearchShare
	}
	for i, project := range projects {
		share := project.ResearchShare
		if sumShare <= 0 {
			share = 1 / float64(len(projects))
		}
		targets[i] = roundHours(researchTarget * share)
	}
	diff := roundHours(researchTarget - sumFloat(targets))
	if len(targets) > 0 && math.Abs(diff) >= 0.01 {
		// 把四舍五入误差放到最后一个项目，确保项目目标合计与月度目标一致。
		targets[len(targets)-1] = roundHours(targets[len(targets)-1] + diff)
	}
	_ = staff
	return targets
}

func buildDailyTargets(days []AttendanceDay, workingIndexes []int, researchRatio, researchTarget float64) map[int]float64 {
	targets := map[int]float64{}
	for _, dayIndex := range workingIndexes {
		targets[dayIndex] = roundOneDecimal(days[dayIndex].WorkHours * researchRatio)
		if targets[dayIndex] > days[dayIndex].WorkHours {
			targets[dayIndex] = days[dayIndex].WorkHours
		}
	}
	diff := roundHours(researchTarget - sumMap(targets))
	if math.Abs(diff) < 0.01 || len(workingIndexes) == 0 {
		return targets
	}

	// 月度目标必须准确，允许最后少量差异以两位小数落在可承载的工作日上。
	if diff > 0 {
		for i := len(workingIndexes) - 1; i >= 0 && math.Abs(diff) >= 0.01; i-- {
			dayIndex := workingIndexes[i]
			room := roundHours(days[dayIndex].WorkHours - targets[dayIndex])
			add := math.Min(room, diff)
			if add <= 0 {
				continue
			}
			targets[dayIndex] = roundHours(targets[dayIndex] + add)
			diff = roundHours(diff - add)
		}
	} else {
		for i := len(workingIndexes) - 1; i >= 0 && math.Abs(diff) >= 0.01; i-- {
			dayIndex := workingIndexes[i]
			reduce := math.Min(targets[dayIndex], -diff)
			if reduce <= 0 {
				continue
			}
			targets[dayIndex] = roundHours(targets[dayIndex] - reduce)
			diff = roundHours(diff + reduce)
		}
	}
	return targets
}

func allocateProjectHours(days []AttendanceDay, workingIndexes []int, projectTargets []float64, dailyTargets map[int]float64, staff StaffRule, global GlobalConfig) map[int]map[int]float64 {
	allocations := map[int]map[int]float64{}
	projectRemaining := append([]float64(nil), projectTargets...)
	dailyRemaining := map[int]float64{}
	for dayIndex, value := range dailyTargets {
		dailyRemaining[dayIndex] = roundHours(value)
	}

	step := staff.ProjectShuffleStep
	if step <= 0 {
		step = global.ProjectShuffleStep
	}
	if step <= 0 {
		step = 7
	}
	maxProjects := staff.MaxProjectsPerResearchDay
	if maxProjects <= 0 {
		maxProjects = global.MaxProjectsPerDay
	}
	if maxProjects <= 0 {
		maxProjects = len(projectTargets)
	}
	minChunk := staff.MinProjectDayHours
	if minChunk <= 0 {
		minChunk = global.MinProjectDayHours
	}
	if minChunk <= 0 {
		minChunk = 1.5
	}

	for projectIndex := range projectTargets {
		start := 0
		if len(workingIndexes) > 0 {
			start = (projectIndex * step) % len(workingIndexes)
		}
		guard := 0
		for projectRemaining[projectIndex] > 0.009 && guard < len(workingIndexes)*20 {
			guard++
			if len(workingIndexes) == 0 {
				break
			}
			dayIndex := workingIndexes[(start+guard-1)%len(workingIndexes)]
			if dailyRemaining[dayIndex] <= 0.009 {
				continue
			}
			if allocations[dayIndex] == nil {
				allocations[dayIndex] = map[int]float64{}
			}
			if allocations[dayIndex][projectIndex] == 0 && len(allocations[dayIndex]) >= maxProjects {
				continue
			}
			chunk := minFloat(minChunk, projectRemaining[projectIndex], dailyRemaining[dayIndex])
			if projectRemaining[projectIndex] < minChunk || dailyRemaining[dayIndex] < minChunk {
				chunk = minFloat(projectRemaining[projectIndex], dailyRemaining[dayIndex])
			}
			chunk = roundHours(chunk)
			if chunk <= 0 {
				continue
			}
			allocations[dayIndex][projectIndex] = roundHours(allocations[dayIndex][projectIndex] + chunk)
			projectRemaining[projectIndex] = roundHours(projectRemaining[projectIndex] - chunk)
			dailyRemaining[dayIndex] = roundHours(dailyRemaining[dayIndex] - chunk)
		}
	}

	// 若项目限制导致仍有日目标未填满，优先补到当日已有项目，避免新增过多项目列。
	for _, dayIndex := range workingIndexes {
		remain := dailyRemaining[dayIndex]
		if remain <= 0.009 {
			continue
		}
		if allocations[dayIndex] == nil {
			allocations[dayIndex] = map[int]float64{}
		}
		projectIndex := projectWithLargestRemaining(projectRemaining)
		if projectIndex < 0 {
			projectIndex = 0
		}
		if len(allocations[dayIndex]) >= maxProjects {
			projectIndex = firstAllocatedProject(allocations[dayIndex])
		}
		allocations[dayIndex][projectIndex] = roundHours(allocations[dayIndex][projectIndex] + remain)
		dailyRemaining[dayIndex] = 0
		if projectIndex < len(projectRemaining) {
			projectRemaining[projectIndex] = roundHours(projectRemaining[projectIndex] - remain)
		}
	}
	_ = days
	return allocations
}

func shareForProject(projects []ProjectRule, index int) float64 {
	sum := 0.0
	for _, project := range projects {
		sum += project.ResearchShare
	}
	if sum <= 0 {
		return 1 / float64(len(projects))
	}
	return projects[index].ResearchShare
}

func sumFloat(values []float64) float64 {
	sum := 0.0
	for _, value := range values {
		sum += value
	}
	return roundHours(sum)
}

func sumMap(values map[int]float64) float64 {
	sum := 0.0
	for _, value := range values {
		sum += value
	}
	return roundHours(sum)
}

func minFloat(values ...float64) float64 {
	if len(values) == 0 {
		return 0
	}
	min := values[0]
	for _, value := range values[1:] {
		if value < min {
			min = value
		}
	}
	return min
}

func projectWithLargestRemaining(values []float64) int {
	best := -1
	bestValue := 0.0
	for i, value := range values {
		if value > bestValue {
			best = i
			bestValue = value
		}
	}
	return best
}

func firstAllocatedProject(values map[int]float64) int {
	for key := range values {
		return key
	}
	return 0
}
