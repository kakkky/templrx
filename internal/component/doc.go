// Package component renders templrx components and external components on
// the server. It wraps their output in an element with the name and the props,
// so that the client side can find the element and run it.
//
// # Kinds of components
//
// Both run on the client side, and they differ in who writes the code that
// runs:
//
//   - templrx component ([Component]): a templ component that calls State and
//     the like. The compiler compiles it to JavaScript. It is wrapped in
//     <templrx-component>.
//   - external component ([ExternalComponent]): a templ component that calls
//     templrx.Impl. The user implements it in TypeScript. It is rendered as
//     <templrx-external-component>.
//
// The props are an array for a templrx component and an object for an
// external component. See the doc of props for why.
//
// # Roots and children
//
// Components form a tree of roots and their children. A component rendered
// inside a templrx component is a child, and the others are roots. When
// rendering on the server, a root templrx component puts a value that marks
// children into the ctx it renders its contents with, and the components
// inside see it and know they are children. The contents of a Slot remove that
// value with ToRoot, so the components inside become new roots.
//
// An external component tells whether it is a root or a child by the same
// value. Its contents are made by the TypeScript implementation, so it has no
// children.
//
//	templ component
//	├── templrx component              // Root
//	│   ├── templrx component          // Child
//	│   │   └── templrx component      // Child
//	│   ├── external component         // Child
//	│   └── Slot
//	│       ├── templrx component      // Root
//	│       └── external component     // Root
//	├── templrx component              // Root
//	└── external component             // Root
//
// Roots and children write different things:
//
//   - root: writes the name and the props. The client side starts running it
//     with these props. The props are sent from the server, so they are
//     limited to values that can be JSON, and a func is an error.
//   - child: writes only the name. On the client side, the parent templrx
//     component passes the props when it renders. They are made in the
//     JavaScript of the parent, so they can include funcs.
//
// # Example output
//
// When Parent, Child, and Item are templrx components and Editor and Chart are
// external components:
//
//	<templrx-component data-name="example.com/app.Parent" data-props='[1]'>    <!-- Root -->
//		<templrx-component data-name="example.com/app.Child">...</templrx-component>    <!-- Child -->
//		<templrx-external-component data-name="example.com/app.Editor"></templrx-external-component>    <!-- Child -->
//		<templrx-slot id="slot">
//			<templrx-component data-name="example.com/app.Item" data-props='[2]'>...</templrx-component>    <!-- Root -->
//		</templrx-slot>
//	</templrx-component>
//	<templrx-external-component data-name="example.com/app.Chart" data-props='{"values":[1,2]}'></templrx-external-component>    <!-- Root -->
package component
