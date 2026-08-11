import Foundation

public struct TranslateAudioJobResponse: Codable {
    public let data: TranslateAudioJob

    public init(
        data: TranslateAudioJob
    ) {
        self.data = data
    }
}
