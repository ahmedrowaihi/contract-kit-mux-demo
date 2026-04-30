import Foundation

public protocol PlaybackRestrictionsAPI {
    /// GET /video/v1/playback-restrictions
    func listPlaybackRestrictions(
        page: Int32?,
        limit: Int32?,
        options: RequestOptions
    ) async throws -> ListPlaybackRestrictionsResponse

    /// GET /video/v1/playback-restrictions
    func listPlaybackRestrictionsWithResponse(
        page: Int32?,
        limit: Int32?,
        options: RequestOptions
    ) async throws -> (ListPlaybackRestrictionsResponse, HTTPURLResponse)

    /// POST /video/v1/playback-restrictions
    func createPlaybackRestriction(
        body: CreatePlaybackRestrictionRequest,
        options: RequestOptions
    ) async throws -> PlaybackRestrictionResponse

    /// POST /video/v1/playback-restrictions
    func createPlaybackRestrictionWithResponse(
        body: CreatePlaybackRestrictionRequest,
        options: RequestOptions
    ) async throws -> (PlaybackRestrictionResponse, HTTPURLResponse)

    /// GET /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}
    func getPlaybackRestriction(
        PLAYBACKRESTRICTIONID: String,
        options: RequestOptions
    ) async throws -> PlaybackRestrictionResponse

    /// GET /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}
    func getPlaybackRestrictionWithResponse(
        PLAYBACKRESTRICTIONID: String,
        options: RequestOptions
    ) async throws -> (PlaybackRestrictionResponse, HTTPURLResponse)

    /// DELETE /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}
    func deletePlaybackRestriction(
        PLAYBACKRESTRICTIONID: String,
        options: RequestOptions
    ) async throws

    /// DELETE /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}
    func deletePlaybackRestrictionWithResponse(
        PLAYBACKRESTRICTIONID: String,
        options: RequestOptions
    ) async throws -> HTTPURLResponse

    /// PUT /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}/referrer
    func updateReferrerDomainRestriction(
        PLAYBACKRESTRICTIONID: String,
        body: UpdateReferrerDomainRestrictionRequest,
        options: RequestOptions
    ) async throws -> PlaybackRestrictionResponse

    /// PUT /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}/referrer
    func updateReferrerDomainRestrictionWithResponse(
        PLAYBACKRESTRICTIONID: String,
        body: UpdateReferrerDomainRestrictionRequest,
        options: RequestOptions
    ) async throws -> (PlaybackRestrictionResponse, HTTPURLResponse)

    /// PUT /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}/user_agent
    func updateUserAgentRestriction(
        PLAYBACKRESTRICTIONID: String,
        body: UpdateUserAgentRestrictionRequest,
        options: RequestOptions
    ) async throws -> PlaybackRestrictionResponse

    /// PUT /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}/user_agent
    func updateUserAgentRestrictionWithResponse(
        PLAYBACKRESTRICTIONID: String,
        body: UpdateUserAgentRestrictionRequest,
        options: RequestOptions
    ) async throws -> (PlaybackRestrictionResponse, HTTPURLResponse)
}
