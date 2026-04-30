import Foundation

public struct WebhookAskQuestionsJob_Outputs: Codable {
    public let answers: [WebhookAskQuestionsJob_Outputs_Answers]

    public init(
        answers: [WebhookAskQuestionsJob_Outputs_Answers]
    ) {
        self.answers = answers
    }
}
