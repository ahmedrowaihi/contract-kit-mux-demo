import Foundation

public struct GenerateChaptersJobOutputs: Codable {
    public let chapters: [GenerateChaptersJobOutputs_Chapters]

    public init(
        chapters: [GenerateChaptersJobOutputs_Chapters]
    ) {
        self.chapters = chapters
    }
}
