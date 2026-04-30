import Foundation

public struct AskQuestionsJobResponse: Codable {
    public let data: AskQuestionsJob

    public init(
        data: AskQuestionsJob
    ) {
        self.data = data
    }
}
