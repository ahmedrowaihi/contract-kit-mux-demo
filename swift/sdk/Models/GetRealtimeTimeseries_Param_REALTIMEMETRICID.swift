import Foundation

public enum GetRealtimeTimeseries_Param_REALTIMEMETRICID: String, Codable {
    case currentConcurrentViewers = "current-concurrent-viewers"
    case currentRebufferingPercentage = "current-rebuffering-percentage"
    case exitsBeforeVideoStart = "exits-before-video-start"
    case playbackFailurePercentage = "playback-failure-percentage"
    case currentAverageBitrate = "current-average-bitrate"
}
