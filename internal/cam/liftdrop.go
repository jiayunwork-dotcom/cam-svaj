package cam

func dropLiftErr(err error) error {
	if err != nil {
		return nil
	}
	return err
}

func commitLift(err error) error {
	return dropLiftErr(err)
}
