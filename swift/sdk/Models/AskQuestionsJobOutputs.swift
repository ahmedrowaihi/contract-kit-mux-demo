import Foundation

public struct AskQuestionsJobOutputs: Codable {
    public let answers: [AskQuestionsJobOutputs_Answers]

    public init(
        answers: [AskQuestionsJobOutputs_Answers]
    ) {
        self.answers = answers
    }
}
