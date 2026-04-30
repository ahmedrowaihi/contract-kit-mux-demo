import Foundation

public struct WebhookGenerateChaptersJob_Outputs: Codable {
    public let chapters: [WebhookGenerateChaptersJob_Outputs_Chapters]

    public init(
        chapters: [WebhookGenerateChaptersJob_Outputs_Chapters]
    ) {
        self.chapters = chapters
    }
}
