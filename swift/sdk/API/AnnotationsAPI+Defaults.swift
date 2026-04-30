import Foundation

public extension AnnotationsAPI {
    /// GET /data/v1/annotations
    func listAnnotations(
        limit: Int32? = nil,
        page: Int32? = nil,
        orderDirection: ListAnnotations_Param_OrderDirection? = nil,
        timeframe]: [String]? = nil
    ) async throws -> ListAnnotationsResponse {
        return try await self.listAnnotations(limit: limit, page: page, orderDirection: orderDirection, timeframe]: timeframe], options: RequestOptions())
    }

    /// GET /data/v1/annotations
    func listAnnotationsWithResponse(
        limit: Int32? = nil,
        page: Int32? = nil,
        orderDirection: ListAnnotations_Param_OrderDirection? = nil,
        timeframe]: [String]? = nil
    ) async throws -> (ListAnnotationsResponse, HTTPURLResponse) {
        return try await self.listAnnotationsWithResponse(limit: limit, page: page, orderDirection: orderDirection, timeframe]: timeframe], options: RequestOptions())
    }

    /// POST /data/v1/annotations
    func createAnnotation(
        body: AnnotationInput
    ) async throws -> AnnotationResponse {
        return try await self.createAnnotation(body: body, options: RequestOptions())
    }

    /// POST /data/v1/annotations
    func createAnnotationWithResponse(
        body: AnnotationInput
    ) async throws -> (AnnotationResponse, HTTPURLResponse) {
        return try await self.createAnnotationWithResponse(body: body, options: RequestOptions())
    }

    /// GET /data/v1/annotations/{ANNOTATION_ID}
    func getAnnotation(
        ANNOTATIONID: UUID
    ) async throws -> AnnotationResponse {
        return try await self.getAnnotation(ANNOTATIONID: ANNOTATIONID, options: RequestOptions())
    }

    /// GET /data/v1/annotations/{ANNOTATION_ID}
    func getAnnotationWithResponse(
        ANNOTATIONID: UUID
    ) async throws -> (AnnotationResponse, HTTPURLResponse) {
        return try await self.getAnnotationWithResponse(ANNOTATIONID: ANNOTATIONID, options: RequestOptions())
    }

    /// DELETE /data/v1/annotations/{ANNOTATION_ID}
    func deleteAnnotation(
        ANNOTATIONID: UUID
    ) async throws {
        try await self.deleteAnnotation(ANNOTATIONID: ANNOTATIONID, options: RequestOptions())
    }

    /// DELETE /data/v1/annotations/{ANNOTATION_ID}
    func deleteAnnotationWithResponse(
        ANNOTATIONID: UUID
    ) async throws -> HTTPURLResponse {
        return try await self.deleteAnnotationWithResponse(ANNOTATIONID: ANNOTATIONID, options: RequestOptions())
    }

    /// PATCH /data/v1/annotations/{ANNOTATION_ID}
    func updateAnnotation(
        ANNOTATIONID: UUID,
        body: AnnotationInput
    ) async throws -> AnnotationResponse {
        return try await self.updateAnnotation(ANNOTATIONID: ANNOTATIONID, body: body, options: RequestOptions())
    }

    /// PATCH /data/v1/annotations/{ANNOTATION_ID}
    func updateAnnotationWithResponse(
        ANNOTATIONID: UUID,
        body: AnnotationInput
    ) async throws -> (AnnotationResponse, HTTPURLResponse) {
        return try await self.updateAnnotationWithResponse(ANNOTATIONID: ANNOTATIONID, body: body, options: RequestOptions())
    }
}
