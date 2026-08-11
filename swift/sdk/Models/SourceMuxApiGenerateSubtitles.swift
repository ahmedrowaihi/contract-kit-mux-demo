import Foundation

public struct SourceMuxApiGenerateSubtitles: Codable {
    public let via: SourceMuxApiGenerateSubtitles_Via
    public let action: SourceMuxApiGenerateSubtitles_Action
    public let params: SourceMuxApiGenerateSubtitlesParams?

    public init(
        via: SourceMuxApiGenerateSubtitles_Via,
        action: SourceMuxApiGenerateSubtitles_Action,
        params: SourceMuxApiGenerateSubtitlesParams? = nil
    ) {
        self.via = via
        self.action = action
        self.params = params
    }
}
