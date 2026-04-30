import Foundation

public extension PlaybackRestrictionsAPI {
    /// GET /video/v1/playback-restrictions
    func listPlaybackRestrictions(
        page: Int32? = nil,
        limit: Int32? = nil
    ) async throws -> ListPlaybackRestrictionsResponse {
        return try await self.listPlaybackRestrictions(page: page, limit: limit, options: RequestOptions())
    }

    /// GET /video/v1/playback-restrictions
    func listPlaybackRestrictionsWithResponse(
        page: Int32? = nil,
        limit: Int32? = nil
    ) async throws -> (ListPlaybackRestrictionsResponse, HTTPURLResponse) {
        return try await self.listPlaybackRestrictionsWithResponse(page: page, limit: limit, options: RequestOptions())
    }

    /// POST /video/v1/playback-restrictions
    func createPlaybackRestriction(
        body: CreatePlaybackRestrictionRequest
    ) async throws -> PlaybackRestrictionResponse {
        return try await self.createPlaybackRestriction(body: body, options: RequestOptions())
    }

    /// POST /video/v1/playback-restrictions
    func createPlaybackRestrictionWithResponse(
        body: CreatePlaybackRestrictionRequest
    ) async throws -> (PlaybackRestrictionResponse, HTTPURLResponse) {
        return try await self.createPlaybackRestrictionWithResponse(body: body, options: RequestOptions())
    }

    /// GET /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}
    func getPlaybackRestriction(
        PLAYBACKRESTRICTIONID: String
    ) async throws -> PlaybackRestrictionResponse {
        return try await self.getPlaybackRestriction(PLAYBACKRESTRICTIONID: PLAYBACKRESTRICTIONID, options: RequestOptions())
    }

    /// GET /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}
    func getPlaybackRestrictionWithResponse(
        PLAYBACKRESTRICTIONID: String
    ) async throws -> (PlaybackRestrictionResponse, HTTPURLResponse) {
        return try await self.getPlaybackRestrictionWithResponse(PLAYBACKRESTRICTIONID: PLAYBACKRESTRICTIONID, options: RequestOptions())
    }

    /// DELETE /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}
    func deletePlaybackRestriction(
        PLAYBACKRESTRICTIONID: String
    ) async throws {
        try await self.deletePlaybackRestriction(PLAYBACKRESTRICTIONID: PLAYBACKRESTRICTIONID, options: RequestOptions())
    }

    /// DELETE /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}
    func deletePlaybackRestrictionWithResponse(
        PLAYBACKRESTRICTIONID: String
    ) async throws -> HTTPURLResponse {
        return try await self.deletePlaybackRestrictionWithResponse(PLAYBACKRESTRICTIONID: PLAYBACKRESTRICTIONID, options: RequestOptions())
    }

    /// PUT /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}/referrer
    func updateReferrerDomainRestriction(
        PLAYBACKRESTRICTIONID: String,
        body: UpdateReferrerDomainRestrictionRequest
    ) async throws -> PlaybackRestrictionResponse {
        return try await self.updateReferrerDomainRestriction(PLAYBACKRESTRICTIONID: PLAYBACKRESTRICTIONID, body: body, options: RequestOptions())
    }

    /// PUT /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}/referrer
    func updateReferrerDomainRestrictionWithResponse(
        PLAYBACKRESTRICTIONID: String,
        body: UpdateReferrerDomainRestrictionRequest
    ) async throws -> (PlaybackRestrictionResponse, HTTPURLResponse) {
        return try await self.updateReferrerDomainRestrictionWithResponse(PLAYBACKRESTRICTIONID: PLAYBACKRESTRICTIONID, body: body, options: RequestOptions())
    }

    /// PUT /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}/user_agent
    func updateUserAgentRestriction(
        PLAYBACKRESTRICTIONID: String,
        body: UpdateUserAgentRestrictionRequest
    ) async throws -> PlaybackRestrictionResponse {
        return try await self.updateUserAgentRestriction(PLAYBACKRESTRICTIONID: PLAYBACKRESTRICTIONID, body: body, options: RequestOptions())
    }

    /// PUT /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}/user_agent
    func updateUserAgentRestrictionWithResponse(
        PLAYBACKRESTRICTIONID: String,
        body: UpdateUserAgentRestrictionRequest
    ) async throws -> (PlaybackRestrictionResponse, HTTPURLResponse) {
        return try await self.updateUserAgentRestrictionWithResponse(PLAYBACKRESTRICTIONID: PLAYBACKRESTRICTIONID, body: body, options: RequestOptions())
    }
}
