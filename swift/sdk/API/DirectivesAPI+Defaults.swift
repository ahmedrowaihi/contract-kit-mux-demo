import Foundation

public extension DirectivesAPI {
    /// GET /robots/v0/directives
    func listDirectives(
        limit: Int? = nil,
        page: Int? = nil
    ) async throws -> DirectiveListResponse {
        return try await self.listDirectives(limit: limit, page: page, options: RequestOptions())
    }

    /// GET /robots/v0/directives
    func listDirectivesWithResponse(
        limit: Int? = nil,
        page: Int? = nil
    ) async throws -> (DirectiveListResponse, HTTPURLResponse) {
        return try await self.listDirectivesWithResponse(limit: limit, page: page, options: RequestOptions())
    }

    /// POST /robots/v0/directives
    func createDirective(
        body: CreateDirectiveRequest
    ) async throws -> DirectiveResponse {
        return try await self.createDirective(body: body, options: RequestOptions())
    }

    /// POST /robots/v0/directives
    func createDirectiveWithResponse(
        body: CreateDirectiveRequest
    ) async throws -> (DirectiveResponse, HTTPURLResponse) {
        return try await self.createDirectiveWithResponse(body: body, options: RequestOptions())
    }

    /// GET /robots/v0/directives/{DIRECTIVE_ID}
    func getDirective(
        DIRECTIVEID: String
    ) async throws -> DirectiveResponse {
        return try await self.getDirective(DIRECTIVEID: DIRECTIVEID, options: RequestOptions())
    }

    /// GET /robots/v0/directives/{DIRECTIVE_ID}
    func getDirectiveWithResponse(
        DIRECTIVEID: String
    ) async throws -> (DirectiveResponse, HTTPURLResponse) {
        return try await self.getDirectiveWithResponse(DIRECTIVEID: DIRECTIVEID, options: RequestOptions())
    }

    /// DELETE /robots/v0/directives/{DIRECTIVE_ID}
    func deleteDirective(
        DIRECTIVEID: String
    ) async throws {
        try await self.deleteDirective(DIRECTIVEID: DIRECTIVEID, options: RequestOptions())
    }

    /// DELETE /robots/v0/directives/{DIRECTIVE_ID}
    func deleteDirectiveWithResponse(
        DIRECTIVEID: String
    ) async throws -> HTTPURLResponse {
        return try await self.deleteDirectiveWithResponse(DIRECTIVEID: DIRECTIVEID, options: RequestOptions())
    }

    /// GET /robots/v0/directives/{DIRECTIVE_ID}/runs
    func listDirectiveRuns(
        DIRECTIVEID: String,
        limit: Int? = nil,
        page: Int? = nil
    ) async throws -> DirectiveRunListResponse {
        return try await self.listDirectiveRuns(DIRECTIVEID: DIRECTIVEID, limit: limit, page: page, options: RequestOptions())
    }

    /// GET /robots/v0/directives/{DIRECTIVE_ID}/runs
    func listDirectiveRunsWithResponse(
        DIRECTIVEID: String,
        limit: Int? = nil,
        page: Int? = nil
    ) async throws -> (DirectiveRunListResponse, HTTPURLResponse) {
        return try await self.listDirectiveRunsWithResponse(DIRECTIVEID: DIRECTIVEID, limit: limit, page: page, options: RequestOptions())
    }

    /// POST /robots/v0/directives/{DIRECTIVE_ID}/runs
    func runDirective(
        DIRECTIVEID: String,
        body: RunDirectiveRequest
    ) async throws -> DirectiveRunResponse {
        return try await self.runDirective(DIRECTIVEID: DIRECTIVEID, body: body, options: RequestOptions())
    }

    /// POST /robots/v0/directives/{DIRECTIVE_ID}/runs
    func runDirectiveWithResponse(
        DIRECTIVEID: String,
        body: RunDirectiveRequest
    ) async throws -> (DirectiveRunResponse, HTTPURLResponse) {
        return try await self.runDirectiveWithResponse(DIRECTIVEID: DIRECTIVEID, body: body, options: RequestOptions())
    }

    /// GET /robots/v0/directives/{DIRECTIVE_ID}/runs/{RUN_ID}
    func getDirectiveRun(
        DIRECTIVEID: String,
        RUNID: String
    ) async throws -> DirectiveRunDetailResponse {
        return try await self.getDirectiveRun(DIRECTIVEID: DIRECTIVEID, RUNID: RUNID, options: RequestOptions())
    }

    /// GET /robots/v0/directives/{DIRECTIVE_ID}/runs/{RUN_ID}
    func getDirectiveRunWithResponse(
        DIRECTIVEID: String,
        RUNID: String
    ) async throws -> (DirectiveRunDetailResponse, HTTPURLResponse) {
        return try await self.getDirectiveRunWithResponse(DIRECTIVEID: DIRECTIVEID, RUNID: RUNID, options: RequestOptions())
    }
}
