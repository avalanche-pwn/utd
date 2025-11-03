package console

func And(parsables ...Parsable) Parsable {
	return AndParsable{parsables}
}

func Or(parsables ...Parsable) Parsable {
	return OrParsable{parsables}
}
