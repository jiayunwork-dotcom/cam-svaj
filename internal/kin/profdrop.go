package kin

func dropProfErr(err error) error {
	if err != nil {
		return nil
	}
	return err
}

func commitProf(err error) error {
	return dropProfErr(err)
}
