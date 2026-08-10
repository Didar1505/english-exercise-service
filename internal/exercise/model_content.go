package exercise

type ExerciseContent interface {
	ExerciseType() string
}

type MultipleChoiceContent struct {
	Question      string   `bson:"question"`
	Options       []string `bson:"options"`
	CorrectOption int      `bson:"correct_option"`
}

func (MultipleChoiceContent) ExerciseType() string {
	return "multiple_choice"
}

type FillBlankContent struct {
	Sentence string   `bson:"sentence"`
	Answers  []string `bson:"answers"`
}

func (FillBlankContent) ExerciseType() string {
	return "fill_blank"
}

type WordOrderContent struct {
	Words        []string `bson:"words"`
	CorrectOrder []string `bson:"correct_order"`
}

func (WordOrderContent) ExerciseType() string {
	return "word_order"
}

type MatchingContent struct {
	Pairs []MatchingPair `bson:"pairs"`
}

func (MatchingContent) ExerciseType() string {
	return "matching"
}

type MatchingPair struct {
	Left  string `bson:"left"`
	Right string `bson:"right"`
}
