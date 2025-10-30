package Clean

func CleanWorkSpace(workspace *[][]*string) *[][]*string {
	for i := range *workspace {
		row := (*workspace)[i]
		for j := range row {
			row[j] = nil
		}
	}
	return workspace
}
